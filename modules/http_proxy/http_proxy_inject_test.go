package http_proxy

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func injectionTestResponse(body string) *http.Response {
	req := &http.Request{
		Method: "GET",
		Host:   "example.com",
		URL:    &url.URL{Scheme: "http", Host: "example.com", Path: "/"},
	}
	res := &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
	res.Header.Set("Content-Type", "text/html")
	return res
}

func TestDoScriptInjection(t *testing.T) {
	sess, _ := createMockSession()
	proxy := NewHTTPProxy(sess, "test")
	proxy.jsHook = `<script>hook()</script></head>`

	t.Run("injects before the closing head tag", func(t *testing.T) {
		res := injectionTestResponse("<html><head><title>x</title></head><body>ok</body></html>")
		if err := proxy.doScriptInjection(res, "text/html"); err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		want := "<html><head><title>x</title><script>hook()</script></head><body>ok</body></html>"
		if string(got) != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
	})

	t.Run("leaves the body intact without a closing head tag", func(t *testing.T) {
		const body = "<html><body>no closing head</body></html>"
		res := injectionTestResponse(body)
		if err := proxy.doScriptInjection(res, "text/html"); err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != body {
			t.Fatalf("body = %q, want %q", got, body)
		}
	})
}
