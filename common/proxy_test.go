package common

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
)

func withUserTokenList(t *testing.T, tokens []string) {
	t.Helper()
	original := USER_TOKEN_LIST
	t.Cleanup(func() { USER_TOKEN_LIST = original })
	USER_TOKEN_LIST = tokens
}

func TestGetRandCookieWithoutTokens(t *testing.T) {
	withUserTokenList(t, nil)

	index, val := getRandCookie(httptest.NewRequest(http.MethodGet, "/", nil))
	if index != 0 || val != "" {
		t.Errorf("getRandCookie() = (%d, %q), want (0, \"\")", index, val)
	}
}

func TestGetRandCookieWithSingleToken(t *testing.T) {
	withUserTokenList(t, []string{"only-token"})

	index, val := getRandCookie(httptest.NewRequest(http.MethodGet, "/", nil))
	if index != 0 || val != "only-token" {
		t.Errorf("getRandCookie() = (%d, %q), want (0, %q)", index, val, "only-token")
	}
}

func TestGetRandCookieUsesIndexCookie(t *testing.T) {
	withUserTokenList(t, []string{"t0", "t1", "t2"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: RAND_COOKIE_INDEX_NAME, Value: "2"})

	index, val := getRandCookie(req)
	if index != 2 || val != "t2" {
		t.Errorf("getRandCookie() = (%d, %q), want (2, %q)", index, val, "t2")
	}
}

func TestGetRandCookieWithInvalidIndexCookie(t *testing.T) {
	withUserTokenList(t, []string{"t0", "t1"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: RAND_COOKIE_INDEX_NAME, Value: "not-a-number"})

	index, val := getRandCookie(req)
	if index != 0 || val != "" {
		t.Errorf("getRandCookie() = (%d, %q), want (0, \"\") for an unparsable index", index, val)
	}
}

func TestGetRandCookieWithOutOfRangeIndexCookieFallsBackToRandom(t *testing.T) {
	withUserTokenList(t, []string{"t0", "t1"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: RAND_COOKIE_INDEX_NAME, Value: "99"})

	index, val := getRandCookie(req)
	if index < 0 || index >= len(USER_TOKEN_LIST) {
		t.Fatalf("getRandCookie() index = %d, want a valid index", index)
	}
	if val != USER_TOKEN_LIST[index] {
		t.Errorf("getRandCookie() = (%d, %q), want token %q", index, val, USER_TOKEN_LIST[index])
	}
}

func TestReplaceResBody(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		scheme string
		host   string
		want   string
	}{
		{
			name:   "https replaces host only",
			body:   `var a = "https://www.bing.com/turing";`,
			scheme: "https",
			host:   "bing.example.com",
			want:   `var a = "https://bing.example.com/turing";`,
		},
		{
			name:   "http replaces full domain",
			body:   `var a = "https://www.bing.com/turing";`,
			scheme: "http",
			host:   "localhost:8080",
			want:   `var a = "http://localhost:8080/turing";`,
		},
		{
			name:   "body without bing url is untouched",
			body:   `var a = 1;`,
			scheme: "https",
			host:   "bing.example.com",
			want:   `var a = 1;`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := replaceResBody(c.body, c.scheme, c.host); got != c.want {
				t.Errorf("replaceResBody() = %q, want %q", got, c.want)
			}
		})
	}
}

func newResponseWithBody(body io.Reader) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(body),
	}
}

func TestModifyGzipBody(t *testing.T) {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write([]byte(`fetch("https://www.bing.com/turing")`)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	res := newResponseWithBody(&compressed)
	if err := modifyGzipBody(res, "http", "localhost:8080"); err != nil {
		t.Fatalf("modifyGzipBody() error = %v", err)
	}

	gz, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatalf("response body is not gzip encoded: %v", err)
	}
	defer gz.Close()
	got, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	want := `fetch("http://localhost:8080/turing")`
	if string(got) != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if res.Header.Get("Content-Length") == "" {
		t.Error("Content-Length header should be set")
	}
}

func TestModifyGzipBodyWithInvalidBody(t *testing.T) {
	res := newResponseWithBody(strings.NewReader("not gzip"))
	if err := modifyGzipBody(res, "http", "localhost:8080"); err == nil {
		t.Error("modifyGzipBody() should fail on a non gzip body")
	}
}

func TestModifyBrBody(t *testing.T) {
	var compressed bytes.Buffer
	writer := brotli.NewWriter(&compressed)
	if _, err := writer.Write([]byte(`fetch("https://www.bing.com/turing")`)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	res := newResponseWithBody(&compressed)
	if err := modifyBrBody(res, "https", "bing.example.com"); err != nil {
		t.Fatalf("modifyBrBody() error = %v", err)
	}

	got, err := io.ReadAll(brotli.NewReader(res.Body))
	if err != nil {
		t.Fatalf("response body is not brotli encoded: %v", err)
	}
	want := `fetch("https://bing.example.com/turing")`
	if string(got) != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestModifyDefaultBody(t *testing.T) {
	res := newResponseWithBody(strings.NewReader(`fetch("https://www.bing.com/turing")`))
	if err := modifyDefaultBody(res, "http", "localhost:8080"); err != nil {
		t.Fatalf("modifyDefaultBody() error = %v", err)
	}

	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := `fetch("http://localhost:8080/turing")`
	if string(got) != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if res.Header.Get("Content-Length") != strconv.Itoa(len(want)) {
		t.Errorf("Content-Length = %q, want %d", res.Header.Get("Content-Length"), len(want))
	}
}

func TestDirectorRewritesRequestForTarget(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/search?q=test", nil)
	req.Header.Set("X-Unwanted-Header", "should be removed")
	req.Header.Set("Accept-Language", "en-US")

	proxy.Director(req)

	if req.URL.Host != BING_URL.Host || req.Host != BING_URL.Host || req.URL.Scheme != BING_URL.Scheme {
		t.Errorf("request not retargeted: scheme=%q url host=%q host=%q", req.URL.Scheme, req.URL.Host, req.Host)
	}
	if req.Header.Get("Referer") != BING_URL.String()+"/search?q=Bing+AI" {
		t.Errorf("Referer = %q", req.Header.Get("Referer"))
	}
	if req.Header.Get("X-Unwanted-Header") != "" {
		t.Error("headers outside of KEEP_REQ_HEADER_MAP should be dropped")
	}
	if req.Header.Get("Accept-Language") != "en-US" {
		t.Error("headers inside KEEP_REQ_HEADER_MAP should be kept")
	}
	if req.Header.Get("X-Forwarded-For") == "" {
		t.Error("X-Forwarded-For should be set to a random ip")
	}
}

func TestDirectorKeepsRandomIPFromCookie(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	req.AddCookie(&http.Cookie{Name: RAND_IP_COOKIE_NAME, Value: "1.2.3.4"})

	proxy.Director(req)

	if got := req.Header.Get("X-Forwarded-For"); got != "1.2.3.4" {
		t.Errorf("X-Forwarded-For = %q, want %q", got, "1.2.3.4")
	}
}

func TestDirectorSetsUserAgentByDeviceType(t *testing.T) {
	withUserTokenList(t, nil)

	mobileReq := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	mobileReq.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 13) Mobile")
	NewSingleHostReverseProxy(BING_URL).Director(mobileReq)
	if !strings.Contains(mobileReq.UserAgent(), "iPhone") {
		t.Errorf("mobile User-Agent = %q, want an iPhone user agent", mobileReq.UserAgent())
	}

	desktopReq := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	desktopReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0)")
	NewSingleHostReverseProxy(BING_URL).Director(desktopReq)
	if !strings.Contains(desktopReq.UserAgent(), "Edg/") {
		t.Errorf("desktop User-Agent = %q, want an Edge user agent", desktopReq.UserAgent())
	}
}

func TestDirectorAddsRandomUserTokenWhenNotLoggedIn(t *testing.T) {
	withUserTokenList(t, []string{"token-a"})

	proxy := NewSingleHostReverseProxy(BING_URL)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)

	proxy.Director(req)

	ck, err := req.Cookie(USER_TOKEN_COOKIE_NAME)
	if err != nil {
		t.Fatalf("expected cookie %s to be added: %v", USER_TOKEN_COOKIE_NAME, err)
	}
	if ck.Value != "token-a" {
		t.Errorf("%s cookie = %q, want %q", USER_TOKEN_COOKIE_NAME, ck.Value, "token-a")
	}
}

func TestDirectorKeepsExistingUserToken(t *testing.T) {
	withUserTokenList(t, []string{"token-a"})

	proxy := NewSingleHostReverseProxy(BING_URL)
	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	req.AddCookie(&http.Cookie{Name: USER_TOKEN_COOKIE_NAME, Value: "my-own-token"})

	proxy.Director(req)

	ck, err := req.Cookie(USER_TOKEN_COOKIE_NAME)
	if err != nil {
		t.Fatal(err)
	}
	if ck.Value != "my-own-token" {
		t.Errorf("%s cookie = %q, want the original token to be kept", USER_TOKEN_COOKIE_NAME, ck.Value)
	}
}

func TestModifyResponseStripsRedirectDomainAndCSPHeaders(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	proxy.Director(httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil))

	res := &http.Response{Header: http.Header{}}
	res.Header.Set("Location", "https://cn.bing.com/search?q=test")
	res.Header.Set("Content-Security-Policy-Report-Only", "default-src 'self'")
	res.Header.Set("Report-To", "some-endpoint")

	if err := proxy.ModifyResponse(res); err != nil {
		t.Fatalf("ModifyResponse() error = %v", err)
	}

	if got := res.Header.Get("Location"); got != "/search?q=test" {
		t.Errorf("Location = %q, want %q", got, "/search?q=test")
	}
	if res.Header.Get("Content-Security-Policy-Report-Only") != "" || res.Header.Get("Report-To") != "" {
		t.Error("CSP report headers should be removed")
	}
	if !strings.Contains(res.Header.Get("Set-Cookie"), RAND_IP_COOKIE_NAME) {
		t.Errorf("Set-Cookie = %q, want it to contain %s", res.Header.Get("Set-Cookie"), RAND_IP_COOKIE_NAME)
	}
}

func TestModifyResponseKeepsForeignRedirectLocation(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	proxy.Director(httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil))

	res := &http.Response{Header: http.Header{}}
	res.Header.Set("Location", "https://example.com/foo")

	if err := proxy.ModifyResponse(res); err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Location"); got != "https://example.com/foo" {
		t.Errorf("Location = %q, want it unchanged", got)
	}
}

func TestModifyResponseRewritesJavaScriptBody(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	proxy.Director(httptest.NewRequest(http.MethodGet, "http://localhost:8080/script.js", nil))

	res := newResponseWithBody(strings.NewReader(`fetch("https://www.bing.com/turing")`))
	res.Header.Set("Content-Type", "text/javascript")

	if err := proxy.ModifyResponse(res); err != nil {
		t.Fatalf("ModifyResponse() error = %v", err)
	}

	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "localhost:8080") {
		t.Errorf("body = %q, want the bing domain replaced by the original host", got)
	}
}

func TestErrorHandlerWritesError(t *testing.T) {
	withUserTokenList(t, nil)

	proxy := NewSingleHostReverseProxy(BING_URL)
	recorder := httptest.NewRecorder()
	proxy.ErrorHandler(recorder, httptest.NewRequest(http.MethodGet, "/", nil), io.ErrUnexpectedEOF)

	if got := recorder.Body.String(); got != io.ErrUnexpectedEOF.Error() {
		t.Errorf("body = %q, want %q", got, io.ErrUnexpectedEOF.Error())
	}
}

func TestNewSingleHostReverseProxyUsesSocksTransport(t *testing.T) {
	originalURL, originalUser, originalPwd := SOCKS_URL, SOCKS_USER, SOCKS_PWD
	t.Cleanup(func() { SOCKS_URL, SOCKS_USER, SOCKS_PWD = originalURL, originalUser, originalPwd })

	SOCKS_URL, SOCKS_USER, SOCKS_PWD = "127.0.0.1:1080", "user", "pwd"

	if NewSingleHostReverseProxy(BING_URL).Transport == nil {
		t.Error("Transport should be set when SOCKS_URL is configured")
	}

	SOCKS_URL, SOCKS_USER, SOCKS_PWD = "", "", ""
	if NewSingleHostReverseProxy(BING_URL).Transport != nil {
		t.Error("Transport should be nil when SOCKS_URL is empty")
	}
}
