package helper

import (
	"adams549659584/go-proxy-bingai/common"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAuth(t *testing.T) {
	originalAuthKey := common.AUTH_KEY
	defer func() {
		common.AUTH_KEY = originalAuthKey
	}()
	common.AUTH_KEY = "auth-key"

	tests := []struct {
		name         string
		authKeyValue string
		wantAuth     bool
	}{
		{name: "no cookie", authKeyValue: "", wantAuth: false},
		{name: "wrong cookie", authKeyValue: "wrong-key", wantAuth: false},
		{name: "right cookie", authKeyValue: "auth-key", wantAuth: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/sydney/ChatHub", nil)
			if tt.authKeyValue != "" {
				req.AddCookie(&http.Cookie{
					Name:  common.AUTH_KEY_COOKIE_NAME,
					Value: tt.authKeyValue,
				})
			}
			res := httptest.NewRecorder()

			if got := RequireAuth(res, req); got != tt.wantAuth {
				t.Fatalf("RequireAuth = %t, want %t", got, tt.wantAuth)
			}
			if tt.wantAuth {
				if res.Body.Len() > 0 {
					t.Errorf("body = %s, want empty", res.Body.String())
				}
				return
			}
			if got := res.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %s, want application/json", got)
			}
			if got := res.Body.String(); got != "{\"code\":401,\"message\":\"unauthorized\",\"data\":null}\n" {
				t.Errorf("body = %s, want unauthorized result", got)
			}
		})
	}
}
