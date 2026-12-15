package appui

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBasicAuthUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "Basic Auth")
	typeAuthField(t, tt, "用户名", "Ada")
	typeAuthField(t, tt, "密码", "ui-basic-password")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	authorization := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/basic")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "basic auth response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("Ada:ui-basic-password"))
	if got := <-authorization; got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}
}

func TestAPIKeyHeaderUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "API Key")
	typeAuthField(t, tt, "API Key 名称", "X-UI-API-Key")
	typeAuthField(t, tt, "API Key 值", "ui-header-key")
	chooseAPIKeyLocation(t, tt, "请求头")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	apiKey := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey <- r.Header.Get("X-UI-API-Key")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/header-key")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "API key header response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	if got := <-apiKey; got != "ui-header-key" {
		t.Errorf("X-UI-API-Key = %q, want ui-header-key", got)
	}
}

func TestAPIKeyQueryUISend(t *testing.T) {
	app, tt := newTestAppWithSecrets(t, newMemorySecrets())
	login := app.requests[testLoginID]

	if err := tt.Click("Auth"); err != nil {
		t.Fatal(err)
	}
	chooseAuthType(t, tt, "API Key")
	typeAuthField(t, tt, "API Key 名称", "ui_api_key")
	typeAuthField(t, tt, "API Key 值", "ui-query-key")
	chooseAPIKeyLocation(t, tt, "查询参数")
	tt.Advance(authSecretDebounce + 10*time.Millisecond)
	tt.Frame()

	apiKey := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey <- r.URL.Query().Get("ui_api_key")
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	login.url.Set(server.URL + "/v1/query-key")
	tt.Frame()
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	waitForUI(t, tt, "API key query response", func() bool {
		return !login.sending.Peek() && login.live.Peek() != nil
	})
	if got := <-apiKey; got != "ui-query-key" {
		t.Errorf("ui_api_key = %q, want ui-query-key", got)
	}
}
