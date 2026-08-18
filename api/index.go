package api

import (
	"adams549659584/go-proxy-bingai/api/helper"
	"adams549659584/go-proxy-bingai/common"
	"net/http"
	"strings"
)

// 需要授权码才能访问的路径前缀，均会消耗服务端配置的用户 cookie
var authPathPrefixList = []string{
	"/turing",
	"/sydney",
	"/images/create",
	"/notifications",
}

func needAuth(path string) bool {
	// Bing 路径不区分大小写，此处统一小写后匹配，避免大小写绕过
	lowerPath := strings.ToLower(path)
	for _, prefix := range authPathPrefixList {
		if strings.HasPrefix(lowerPath, prefix) {
			return true
		}
	}
	return false
}

func Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.Redirect(w, r, common.PROXY_WEB_PAGE_PATH, http.StatusFound)
		return
	}
	if needAuth(r.URL.Path) {
		if !helper.CheckAuth(r) {
			helper.UnauthorizedResult(w)
			return
		}
	}
	common.NewSingleHostReverseProxy(common.BING_URL).ServeHTTP(w, r)

}
