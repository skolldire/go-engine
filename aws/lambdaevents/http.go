package lambdaevents

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/aws/aws-lambda-go/events"
)

// HTTP adapts API Gateway HTTP API payload format 2.0.
func HTTP(handler http.Handler) func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return HTTPWithConfig(handler, Config{})
}

// HTTPWithConfig adapts payload format 2.0 with invocation instrumentation.
func HTTPWithConfig(handler http.Handler, cfg Config) func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		var result events.APIGatewayV2HTTPResponse
		if handler == nil || event.Version != "2.0" || event.RequestContext.HTTP.Method == "" || !strings.HasPrefix(event.RawPath, "/") || strings.HasPrefix(event.RawPath, "//") {
			return result, invalid("HTTP API")
		}
		if err := cfg.validate(); err != nil {
			return result, err
		}
		if cfg.Dependencies.Tracer != nil || cfg.Dependencies.ForceFlush != nil || cfg.DeadlineMargin != 0 {
			var finish func()
			ctx, finish = cfg.invocation(ctx, "http", &seen, "http")
			defer finish()
		}
		body, err := gatewayBody(event.Body, event.IsBase64Encoded)
		if err != nil {
			return result, err
		}
		target := event.RawPath
		if event.RawQueryString != "" {
			target += "?" + event.RawQueryString
		}
		req, err := http.NewRequestWithContext(ctx, event.RequestContext.HTTP.Method, target, bytes.NewReader(body))
		if err != nil {
			return result, err
		}
		for name, value := range event.Headers {
			req.Header.Set(name, value)
		}
		req.Host = req.Header.Get("Host")
		req.RemoteAddr = event.RequestContext.HTTP.SourceIP
		for _, cookie := range event.Cookies {
			req.Header.Add("Cookie", cookie)
		}
		recorder, err := serveGateway(ctx, handler, req)
		if err != nil {
			return result, err
		}
		result.StatusCode = recorder.Code
		headers := recorder.Result().Header
		result.Body, result.IsBase64Encoded = gatewayResponseBody(recorder, headers)
		result.Headers = make(map[string]string)
		for name, values := range headers {
			if name == "Set-Cookie" {
				result.Cookies = append(result.Cookies, values...)
				continue
			}
			result.Headers[name] = strings.Join(values, ",")
		}
		return result, nil
	}
}

// HTTPV1 adapts REST API Lambda proxy requests and HTTP API payload format 1.0.
func HTTPV1(handler http.Handler, cfg Config) func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var seen atomic.Bool
	return func(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		var result events.APIGatewayProxyResponse
		if err := cfg.validate(); err != nil {
			return result, err
		}
		if handler == nil || event.HTTPMethod == "" || !strings.HasPrefix(event.Path, "/") || strings.HasPrefix(event.Path, "//") {
			return result, invalid("REST API")
		}
		ctx, finish := cfg.invocation(ctx, "http", &seen, "http")
		defer finish()
		body, err := gatewayBody(event.Body, event.IsBase64Encoded)
		if err != nil {
			return result, err
		}
		query := gatewayQuery(event.QueryStringParameters, event.MultiValueQueryStringParameters)
		target := url.URL{Path: event.Path, RawQuery: query.Encode()}
		req, err := http.NewRequestWithContext(ctx, event.HTTPMethod, target.RequestURI(), bytes.NewReader(body))
		if err != nil {
			return result, err
		}
		req.Header = gatewayHeaders(event.Headers, event.MultiValueHeaders)
		req.Host = req.Header.Get("Host")
		req.RemoteAddr = event.RequestContext.Identity.SourceIP
		for name, value := range event.PathParameters {
			req.SetPathValue(name, value)
		}
		recorder, err := serveGateway(ctx, handler, req)
		if err != nil {
			return result, err
		}
		headers := recorder.Result().Header
		result.StatusCode = recorder.Code
		result.Body, result.IsBase64Encoded = gatewayResponseBody(recorder, headers)
		result.MultiValueHeaders = headers
		return result, nil
	}
}

func gatewayQuery(single map[string]string, multi map[string][]string) url.Values {
	query := make(url.Values)
	for key, value := range single {
		query.Set(key, value)
	}
	for key, values := range multi {
		query[key] = slices.Clone(values)
	}
	return query
}

func gatewayHeaders(single map[string]string, multi map[string][]string) http.Header {
	headers := make(http.Header)
	for name, value := range single {
		headers.Set(name, value)
	}
	for name, values := range multi {
		headers[http.CanonicalHeaderKey(name)] = slices.Clone(values)
	}
	return headers
}

func gatewayBody(body string, encoded bool) ([]byte, error) {
	if encoded {
		return base64.StdEncoding.DecodeString(body)
	}
	return []byte(body), nil
}

func gatewayResponseBody(recorder *httptest.ResponseRecorder, headers http.Header) (string, bool) {
	body := recorder.Body.String()
	if !utf8.ValidString(body) || headers.Get("Content-Encoding") != "" {
		return base64.StdEncoding.EncodeToString(recorder.Body.Bytes()), true
	}
	return body, false
}

func serveGateway(ctx context.Context, handler http.Handler, req *http.Request) (*httptest.ResponseRecorder, error) {
	recorder := httptest.NewRecorder()
	err := process(ctx, Config{}, Delivery{Source: "http"}, req, nil, func(_ context.Context, req *http.Request) error {
		handler.ServeHTTP(recorder, req)
		return nil
	})
	return recorder, err
}
