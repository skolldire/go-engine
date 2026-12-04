package lambdaevents

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-lambda-go/events"
)

// HTTP adapts API Gateway HTTP API payload format 2.0.
func HTTP(handler http.Handler) func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return func(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		var result events.APIGatewayV2HTTPResponse
		if handler == nil || event.Version != "2.0" || event.RequestContext.HTTP.Method == "" || !strings.HasPrefix(event.RawPath, "/") || strings.HasPrefix(event.RawPath, "//") {
			return result, invalid("HTTP API")
		}
		body := []byte(event.Body)
		if event.IsBase64Encoded {
			var err error
			body, err = base64.StdEncoding.DecodeString(event.Body)
			if err != nil {
				return result, err
			}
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
		recorder := httptest.NewRecorder()
		err = process(ctx, Config{}, Delivery{Source: "http"}, req, nil, func(_ context.Context, req *http.Request) error {
			handler.ServeHTTP(recorder, req)
			return nil
		})
		if err != nil {
			return result, err
		}
		result.StatusCode = recorder.Code
		result.Body = recorder.Body.String()
		result.Headers = make(map[string]string)
		for name, values := range recorder.Result().Header {
			if name == "Set-Cookie" {
				result.Cookies = append(result.Cookies, values...)
				continue
			}
			result.Headers[name] = strings.Join(values, ",")
		}
		if !utf8.ValidString(result.Body) || result.Headers["Content-Encoding"] != "" {
			result.Body = base64.StdEncoding.EncodeToString(recorder.Body.Bytes())
			result.IsBase64Encoded = true
		}
		return result, nil
	}
}
