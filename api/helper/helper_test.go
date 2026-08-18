package helper

import (
	"adams549659584/go-proxy-bingai/common"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder) Response {
	t.Helper()
	var res Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &res); err != nil {
		t.Fatalf("response body %q is not valid json: %v", recorder.Body.String(), err)
	}
	return res
}

func withAuthKey(t *testing.T, key string) {
	t.Helper()
	original := common.AUTH_KEY
	t.Cleanup(func() { common.AUTH_KEY = original })
	common.AUTH_KEY = key
}

func TestCommonResult(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := CommonResult(recorder, http.StatusTeapot, "teapot", map[string]any{"a": "b"}); err != nil {
		t.Fatalf("CommonResult() error = %v", err)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	res := decodeResponse(t, recorder)
	if res.Code != http.StatusTeapot || res.Message != "teapot" {
		t.Errorf("response = %+v, want code %d and message %q", res, http.StatusTeapot, "teapot")
	}
	data, ok := res.Data.(map[string]any)
	if !ok || data["a"] != "b" {
		t.Errorf("data = %#v, want map with a=b", res.Data)
	}
}

func TestCommonResultWithUnencodableData(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := CommonResult(recorder, http.StatusOK, "ok", math.Inf(1))
	if err == nil {
		t.Fatal("CommonResult() should fail for data that cannot be encoded as json")
	}
	var unsupported *json.UnsupportedValueError
	if !errors.As(err, &unsupported) {
		t.Errorf("error = %v, want a json.UnsupportedValueError", err)
	}
}

func TestSuccessResult(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := SuccessResult(recorder, "payload"); err != nil {
		t.Fatalf("SuccessResult() error = %v", err)
	}

	res := decodeResponse(t, recorder)
	if res.Code != http.StatusOK || res.Message != "success" || res.Data != "payload" {
		t.Errorf("response = %+v, want a success response carrying %q", res, "payload")
	}
}

func TestErrorResult(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := ErrorResult(recorder, http.StatusBadRequest, "bad request"); err != nil {
		t.Fatalf("ErrorResult() error = %v", err)
	}

	res := decodeResponse(t, recorder)
	if res.Code != http.StatusBadRequest || res.Message != "bad request" || res.Data != nil {
		t.Errorf("response = %+v, want a bad request response with nil data", res)
	}
}

func TestUnauthorizedResult(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := UnauthorizedResult(recorder); err != nil {
		t.Fatalf("UnauthorizedResult() error = %v", err)
	}

	res := decodeResponse(t, recorder)
	if res.Code != http.StatusUnauthorized || res.Message != "unauthorized" {
		t.Errorf("response = %+v, want an unauthorized response", res)
	}
}

func TestCheckAuthWithoutAuthKeyConfigured(t *testing.T) {
	withAuthKey(t, "")

	if !CheckAuth(httptest.NewRequest(http.MethodGet, "/", nil)) {
		t.Error("CheckAuth() should allow every request when no auth key is configured")
	}
}

func TestCheckAuthWithAuthKey(t *testing.T) {
	withAuthKey(t, "secret")

	cases := []struct {
		name   string
		cookie *http.Cookie
		want   bool
	}{
		{name: "no cookie", cookie: nil, want: false},
		{name: "empty cookie", cookie: &http.Cookie{Name: common.AUTH_KEY_COOKIE_NAME, Value: ""}, want: false},
		{name: "wrong cookie", cookie: &http.Cookie{Name: common.AUTH_KEY_COOKIE_NAME, Value: "nope"}, want: false},
		{name: "other cookie", cookie: &http.Cookie{Name: "other", Value: "secret"}, want: false},
		{name: "matching cookie", cookie: &http.Cookie{Name: common.AUTH_KEY_COOKIE_NAME, Value: "secret"}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if c.cookie != nil {
				req.AddCookie(c.cookie)
			}
			if got := CheckAuth(req); got != c.want {
				t.Errorf("CheckAuth() = %v, want %v", got, c.want)
			}
		})
	}
}
