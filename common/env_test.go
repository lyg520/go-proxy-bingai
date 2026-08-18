package common

import (
	"reflect"
	"sort"
	"testing"
)

func TestInitEnvReadsEnvironment(t *testing.T) {
	t.Cleanup(func() { initEnv() })

	t.Setenv("Go_Proxy_BingAI_Debug", "1")
	t.Setenv("Go_Proxy_BingAI_SOCKS_URL", "127.0.0.1:1080")
	t.Setenv("Go_Proxy_BingAI_SOCKS_USER", "user")
	t.Setenv("Go_Proxy_BingAI_SOCKS_PWD", "pwd")
	t.Setenv("Go_Proxy_BingAI_AUTH_KEY", "secret")

	initEnv()

	if !IS_DEBUG_MODE {
		t.Error("IS_DEBUG_MODE should be true when Go_Proxy_BingAI_Debug is set")
	}
	if SOCKS_URL != "127.0.0.1:1080" || SOCKS_USER != "user" || SOCKS_PWD != "pwd" {
		t.Errorf("socks env not loaded: url=%q user=%q pwd=%q", SOCKS_URL, SOCKS_USER, SOCKS_PWD)
	}
	if AUTH_KEY != "secret" {
		t.Errorf("AUTH_KEY = %q, want %q", AUTH_KEY, "secret")
	}
}

func TestInitEnvWithEmptyEnvironment(t *testing.T) {
	t.Cleanup(func() { initEnv() })

	t.Setenv("Go_Proxy_BingAI_Debug", "")
	t.Setenv("Go_Proxy_BingAI_SOCKS_URL", "")
	t.Setenv("Go_Proxy_BingAI_AUTH_KEY", "")

	initEnv()

	if IS_DEBUG_MODE {
		t.Error("IS_DEBUG_MODE should be false when Go_Proxy_BingAI_Debug is empty")
	}
	if SOCKS_URL != "" || AUTH_KEY != "" {
		t.Errorf("expected empty socks url and auth key, got %q and %q", SOCKS_URL, AUTH_KEY)
	}
}

func TestInitUserTokenCollectsPrefixedEnvVars(t *testing.T) {
	original := USER_TOKEN_LIST
	t.Cleanup(func() { USER_TOKEN_LIST = original })

	t.Setenv(USER_TOKEN_ENV_NAME_PREFIX+"_1", "token1")
	t.Setenv(USER_TOKEN_ENV_NAME_PREFIX+"_2", "token2")
	t.Setenv("Unrelated_Env_Name", "token3")

	USER_TOKEN_LIST = nil
	initUserToken()

	got := append([]string{}, USER_TOKEN_LIST...)
	sort.Strings(got)
	want := []string{"token1", "token2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("USER_TOKEN_LIST = %v, want %v", got, want)
	}
}

func TestInitUserTokenKeepsEmptyValues(t *testing.T) {
	original := USER_TOKEN_LIST
	t.Cleanup(func() { USER_TOKEN_LIST = original })

	t.Setenv(USER_TOKEN_ENV_NAME_PREFIX, "")

	USER_TOKEN_LIST = nil
	initUserToken()

	if len(USER_TOKEN_LIST) != 1 || USER_TOKEN_LIST[0] != "" {
		t.Errorf("USER_TOKEN_LIST = %v, want one empty entry", USER_TOKEN_LIST)
	}
}
