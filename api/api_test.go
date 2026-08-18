package api

import (
	"adams549659584/go-proxy-bingai/common"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// withAuthKey makes CheckAuth require the given cookie value, so handlers can be
// exercised on their unauthorized paths without proxying to bing.
func withAuthKey(t *testing.T, key string) {
	t.Helper()
	original := common.AUTH_KEY
	t.Cleanup(func() { common.AUTH_KEY = original })
	common.AUTH_KEY = key
}

func withUserTokenList(t *testing.T, tokens []string) {
	t.Helper()
	original := common.USER_TOKEN_LIST
	t.Cleanup(func() { common.USER_TOKEN_LIST = original })
	common.USER_TOKEN_LIST = tokens
}

func authCookie(value string) *http.Cookie {
	return &http.Cookie{Name: common.AUTH_KEY_COOKIE_NAME, Value: value}
}

func assertUnauthorized(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &res); err != nil {
		t.Fatalf("body %q is not valid json: %v", recorder.Body.String(), err)
	}
	if res.Code != http.StatusUnauthorized || res.Message != "unauthorized" {
		t.Errorf("response = %+v, want an unauthorized response", res)
	}
}

func TestIndexRedirectsRootToWebPage(t *testing.T) {
	recorder := httptest.NewRecorder()
	Index(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if got := recorder.Header().Get("Location"); got != common.PROXY_WEB_PAGE_PATH {
		t.Errorf("Location = %q, want %q", got, common.PROXY_WEB_PAGE_PATH)
	}
}

func TestIndexRejectsUnauthorizedTuringRequests(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	Index(recorder, httptest.NewRequest(http.MethodGet, "/turing/conversation/create", nil))

	assertUnauthorized(t, recorder)
}

func TestSydneyRejectsUnauthorizedRequests(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	Sydney(recorder, httptest.NewRequest(http.MethodGet, "/sydney/ChatHub", nil))

	assertUnauthorized(t, recorder)
}

func TestWebStaticRejectsUnauthorizedProxyRequests(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	WebStatic(recorder, httptest.NewRequest(http.MethodGet, "/web/not-an-embedded-file", nil))

	assertUnauthorized(t, recorder)
}

func TestWebStaticServesEmbeddedFiles(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	WebStatic(recorder, httptest.NewRequest(http.MethodGet, "/web/manifest.webmanifest", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Body.Len() == 0 {
		t.Error("expected the embedded file to be served")
	}
}

func TestWebStaticServesWebPageWithoutAuth(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	WebStatic(recorder, httptest.NewRequest(http.MethodGet, common.PROXY_WEB_PAGE_PATH, nil))

	// the file server redirects an explicit index.html request to its directory
	if recorder.Code != http.StatusMovedPermanently {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusMovedPermanently)
	}
}

func TestWebStaticServesWebPrefixWithoutAuth(t *testing.T) {
	withAuthKey(t, "secret")

	recorder := httptest.NewRecorder()
	WebStatic(recorder, httptest.NewRequest(http.MethodGet, common.PROXY_WEB_PREFIX_PATH, nil))

	if recorder.Code == http.StatusUnauthorized {
		t.Error("the web prefix path should be served without authorization")
	}
}

func TestSysConf(t *testing.T) {
	cases := []struct {
		name        string
		authKey     string
		tokens      []string
		cookie      *http.Cookie
		wantIsSysCK bool
		wantIsAuth  bool
	}{
		{name: "no auth key and no tokens", authKey: "", tokens: nil, wantIsSysCK: false, wantIsAuth: true},
		{name: "no auth key with tokens", authKey: "", tokens: []string{"t"}, wantIsSysCK: true, wantIsAuth: true},
		{name: "auth key without cookie", authKey: "secret", tokens: []string{"t"}, wantIsSysCK: true, wantIsAuth: false},
		{name: "auth key with cookie", authKey: "secret", tokens: nil, cookie: authCookie("secret"), wantIsSysCK: false, wantIsAuth: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withAuthKey(t, c.authKey)
			withUserTokenList(t, c.tokens)

			req := httptest.NewRequest(http.MethodGet, "/sysconf", nil)
			if c.cookie != nil {
				req.AddCookie(c.cookie)
			}
			recorder := httptest.NewRecorder()
			SysConf(recorder, req)

			var res struct {
				Code int       `json:"code"`
				Data SysConfig `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &res); err != nil {
				t.Fatalf("body %q is not valid json: %v", recorder.Body.String(), err)
			}
			if res.Code != http.StatusOK {
				t.Errorf("code = %d, want %d", res.Code, http.StatusOK)
			}
			if res.Data.IsSysCK != c.wantIsSysCK || res.Data.IsAuth != c.wantIsAuth {
				t.Errorf("data = %+v, want isSysCK=%v isAuth=%v", res.Data, c.wantIsSysCK, c.wantIsAuth)
			}
		})
	}
}
