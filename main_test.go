package main

import "testing"

func TestShouldRunCLI(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{[]string{"WireReq"}, false},
		{[]string{"WireReq", "--updated"}, false},
		{[]string{"WireReq", "--mygo-opened-at-login"}, false},
		{[]string{"WireReq", "list"}, true},
		{[]string{"WireReq", "help"}, true},
		{[]string{"WireReq", "get", "req-1"}, true},
		{[]string{"WireReq", "send", "req-1", "--env-var", "TOKEN=x"}, true},
		{[]string{"WireReq", "unknown"}, true},
	}
	for _, tc := range cases {
		if got := shouldRunCLI(tc.args); got != tc.want {
			t.Errorf("shouldRunCLI(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}
