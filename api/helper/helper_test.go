package helper

import (
	"adams549659584/go-proxy-bingai/common"
	"net/http"
	"testing"
)

func newReqWithAuthCookie(value string) *http.Request {
	req, _ := http.NewRequest(http.MethodGet, "/turing/conversation/create", nil)
	if value != "" {
		req.AddCookie(&http.Cookie{Name: common.AUTH_KEY_COOKIE_NAME, Value: value})
	}
	return req
}

func TestCheckAuthWithoutAuthKey(t *testing.T) {
	common.AUTH_KEY = ""
	if !CheckAuth(newReqWithAuthCookie("")) {
		t.Error("未配置授权码时应放行")
	}
}

func TestCheckAuthWithAuthKey(t *testing.T) {
	common.AUTH_KEY = "secret-auth-key"
	defer func() { common.AUTH_KEY = "" }()

	if CheckAuth(newReqWithAuthCookie("")) {
		t.Error("缺少授权码 cookie 时应拒绝")
	}
	if CheckAuth(newReqWithAuthCookie("secret")) {
		t.Error("授权码前缀匹配不应通过")
	}
	if CheckAuth(newReqWithAuthCookie("wrong-auth-keyx")) {
		t.Error("错误授权码不应通过")
	}
	if !CheckAuth(newReqWithAuthCookie("secret-auth-key")) {
		t.Error("正确授权码应通过")
	}
}
