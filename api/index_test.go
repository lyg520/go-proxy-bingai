package api

import "testing"

func TestNeedAuth(t *testing.T) {
	cases := map[string]bool{
		"/turing/conversation/create": true,
		"/Turing/Conversation/Create": true,
		"/SYDNEY/ChatHub":             true,
		"/images/create":              true,
		"/Images/Create":              true,
		"/search":                     false,
		"/web/index.html":             false,
	}
	for path, expected := range cases {
		if needAuth(path) != expected {
			t.Errorf("needAuth(%q) = %v, want %v", path, !expected, expected)
		}
	}
}
