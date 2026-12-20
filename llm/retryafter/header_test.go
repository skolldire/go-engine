package retryafter

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/skolldire/go-engine/llm"
)

func TestHints(t *testing.T) {
	now := time.Unix(1234567890, 0).UTC()
	for _, tc := range []struct {
		values []string
		state  State
		wait   time.Duration
	}{
		{nil, Missing, 0}, {[]string{"0"}, Immediate, 0}, {[]string{"3"}, Pending, 3 * time.Second},
		{[]string{"-1"}, Invalid, 0}, {[]string{"", "3"}, Invalid, 0}, {[]string{"999999999999999999999"}, Overflow, math.MaxInt64},
		{[]string{now.Add(-time.Second).Format(http.TimeFormat)}, Expired, 0},
		{[]string{now.Add(time.Minute).Format(http.TimeFormat)}, Pending, time.Minute},
	} {
		cause := errors.New("private")
		e := Throttle(http.Header{"Retry-After": tc.values}, false, now, cause)
		if !errors.Is(e, cause) || Inspect(e) != tc.state || e.RetryAfter != tc.wait {
			t.Error(tc, e)
		}
	}
}

func TestInspectTree(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	cause := errors.New("ordinary")
	makeHint := func(value string) *llm.ThrottleError {
		return Throttle(http.Header{"Retry-After": {value}}, false, now, cause)
	}
	zero, pending := makeHint("0"), makeHint("3")
	expired := makeHint(now.Add(-time.Second).Format(http.TimeFormat))
	missing := Throttle(nil, false, now, cause)
	if Inspect(nil) != Missing || Inspect(errors.Join(cause, fmt.Errorf("wrap: %w", cause))) != Missing {
		t.Fatal("unexpected marker")
	}
	for _, tc := range []struct {
		name string
		a, b error
		want State
	}{
		{"zero pending", zero, pending, Invalid},
		{"expired pending", expired, pending, Invalid},
		{"invalid", zero, makeHint("later"), Invalid},
		{"overflow", makeHint("999999999999999999999"), zero, Invalid},
		{"two zeros", zero, makeHint("0"), Invalid},
		{"same wait", pending, makeHint("3"), Invalid},
		{"repeated", zero, zero, Invalid},
		{"missing marker", missing, zero, Invalid},
		{"ordinary", zero, cause, Immediate},
		{"terminal", zero, llm.ErrInvalidInput, Immediate},
		{"one pending", pending, errors.Join(cause, cause), Pending},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range [][2]error{{tc.a, tc.b}, {tc.b, tc.a}} {
				a, b := pair[0], pair[1]
				for _, tree := range []error{errors.Join(a, b), errors.Join(a, cause, b), fmt.Errorf("outer: %w and %w", a, b), errors.Join(fmt.Errorf("first: %w", a), errors.Join(cause, fmt.Errorf("last: %w", b)))} {
					if got := Inspect(tree); got != tc.want {
						t.Errorf("got %s want %s", got, tc.want)
					}
					var throttle *llm.ThrottleError
					if !errors.Is(tree, cause) || !errors.As(tree, &throttle) || !errors.Is(tree, llm.ErrThrottled) {
						t.Fatal("lost cause")
					}
				}
			}
		})
	}
	if Inspect(Throttle(http.Header{"Retry-After": {"0"}}, false, now, pending)) != Invalid || pending.RetryAfter != 3*time.Second || zero.RetryAfter != 0 {
		t.Fatal("nested hint or duration")
	}
	ms := http.Header{"Retry-After-Ms": {"250"}}
	if e := Throttle(ms, true, now, cause); Inspect(e) != Pending || e.RetryAfter != 250*time.Millisecond || Inspect(Throttle(ms, false, now, cause)) != Missing {
		t.Fatal("millisecond opt-in")
	}
}

func BenchmarkInspect(b *testing.B) {
	now := time.Unix(1700000000, 0)
	zero := Throttle(http.Header{"Retry-After": {"0"}}, false, now, nil)
	pending := Throttle(http.Header{"Retry-After": {"3"}}, false, now, nil)
	for name, err := range map[string]error{"single": zero, "joined": errors.Join(zero, pending), "wrapped": fmt.Errorf("outer: %w", errors.Join(errors.New("other"), pending))} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				Inspect(err)
			}
		})
	}
}
