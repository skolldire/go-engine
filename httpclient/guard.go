package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type guard struct {
	next    http.RoundTripper
	origin  origin
	max     int64
	timeout time.Duration
}

type deadlineKey struct{}

func (g *guard) RoundTrip(req *http.Request) (*http.Response, error) {
	deadline := time.Now().Add(g.timeout)
	if req.Response == nil {
		if err := g.admit(req); err != nil {
			closeRequest(req)
			return nil, err
		}
	} else if prev := req.Response.Request; prev != nil {
		if first, ok := prev.Context().Value(deadlineKey{}).(time.Time); ok {
			deadline = first
		}
	}
	ctx, cancel := context.WithDeadline(context.WithValue(req.Context(), deadlineKey{}, deadline), deadline)
	out := req.WithContext(ctx)
	resp, err := g.next.RoundTrip(out)
	if err != nil || resp == nil {
		cancel()
		return resp, err
	}
	resp.Request = out
	if resp.Body == nil {
		resp.Body = http.NoBody
	}
	if req.Method != http.MethodHead && resp.ContentLength > g.max {
		_ = resp.Body.Close()
		cancel()
		return nil, ErrResponseTooLarge
	}
	limited := &limitedBody{body: resp.Body, remaining: g.max, ctx: ctx, cancel: cancel}
	if w, ok := resp.Body.(io.Writer); ok {
		resp.Body = &limitedReadWriter{limitedBody: limited, w: w}
	} else {
		resp.Body = limited
	}
	return resp, nil
}

func (g *guard) admit(req *http.Request) error {
	if req.URL == nil {
		return ErrInvalidCall
	}
	if req.URL.Scheme == "" && req.URL.Host == "" {
		return fmt.Errorf("%w: HTTPClient needs an absolute URL; Do resolves relative ones", ErrInvalidCall)
	}
	return g.origin.allows(req.URL)
}

type limitedBody struct {
	body      io.ReadCloser
	remaining int64
	err       error
	ctx       context.Context
	cancel    context.CancelFunc
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}
	if len(p) == 0 {
		return 0, nil
	}
	if int64(len(p)) > b.remaining+1 {
		p = p[:b.remaining+1]
	}
	n, err := b.body.Read(p)
	if int64(n) > b.remaining {
		n = int(b.remaining)
		b.remaining = 0
		b.err = ErrResponseTooLarge
		return n, b.err
	}
	b.remaining -= int64(n)
	if err != nil {
		if !errors.Is(err, io.EOF) && errors.Is(b.ctx.Err(), context.DeadlineExceeded) && !errors.Is(err, context.DeadlineExceeded) {
			err = fmt.Errorf("%w: %w", context.DeadlineExceeded, err)
		}
		b.cancel()
	}
	return n, err
}

func (b *limitedBody) Close() error {
	err := b.body.Close()
	b.cancel()
	return err
}

type limitedReadWriter struct {
	*limitedBody
	w io.Writer
}

func (b *limitedReadWriter) Write(p []byte) (int, error) { return b.w.Write(p) }

func redirectPolicy(follow bool, limit int) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if !follow {
			return http.ErrUseLastResponse
		}
		if len(via) > limit {
			return fmt.Errorf("%w: limit reached", ErrRedirectNotAllowed)
		}
		target, ok := originOf(req.URL)
		if !ok {
			return fmt.Errorf("%w: not http or https", ErrRedirectNotAllowed)
		}
		first, _ := originOf(via[0].URL)
		if last, _ := originOf(via[len(via)-1].URL); last.scheme == "https" && target.scheme == "http" {
			return fmt.Errorf("%w: https to http", ErrRedirectNotAllowed)
		}
		left := target != first
		for _, hop := range via[1:] {
			if o, _ := originOf(hop.URL); o != first {
				left = true
			}
		}
		if left {
			for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie"} {
				req.Header.Del(name)
			}
		}
		return nil
	}
}
