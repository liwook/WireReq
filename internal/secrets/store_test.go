package secrets

import (
	"errors"
	"testing"

	"github.com/egoist/mygo"
)

type fakeService struct {
	getValue []byte
	getErr   error
	setErr   error
	delErr   error
	key      string
	value    []byte
	deleted  bool
}

func (f *fakeService) Get(key string) ([]byte, error) {
	f.key = key
	return f.getValue, f.getErr
}
func (f *fakeService) Set(key string, value []byte) error {
	f.key, f.value = key, append([]byte(nil), value...)
	return f.setErr
}
func (f *fakeService) Delete(key string) error {
	f.key, f.deleted = key, true
	return f.delErr
}

func TestMyGoStoreGet(t *testing.T) {
	svc := &fakeService{getValue: []byte("secret")}
	store := &MyGoStore{service: svc}
	got, err := store.Get("auth/req/token")
	if err != nil || got != "secret" || svc.key != "auth/req/token" {
		t.Fatalf("Get = %q, %v (key %q)", got, err, svc.key)
	}

	svc.getValue, svc.getErr = nil, mygo.ErrSecretNotFound
	if _, err := store.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Get error = %v, want ErrNotFound", err)
	}

	other := errors.New("keyring locked")
	svc.getErr = other
	if _, err := store.Get("locked"); !errors.Is(err, other) {
		t.Fatalf("locked Get error = %v, want the backend error", err)
	}
}

func TestMyGoStoreSetDelete(t *testing.T) {
	svc := &fakeService{}
	store := &MyGoStore{service: svc}
	if err := store.Set("auth/req/token", "secret"); err != nil {
		t.Fatal(err)
	}
	if svc.key != "auth/req/token" || string(svc.value) != "secret" {
		t.Fatalf("Set called with %q %q", svc.key, svc.value)
	}
	if err := store.Delete("auth/req/token"); err != nil {
		t.Fatal(err)
	}
	if !svc.deleted || svc.key != "auth/req/token" {
		t.Fatalf("Delete not forwarded: %+v", svc)
	}
}

func TestAuthKey(t *testing.T) {
	if got, want := AuthKey("req-7", AuthTokenField), "auth/req-7/token"; got != want {
		t.Errorf("AuthKey = %q, want %q", got, want)
	}
	if AuthTokenField != "token" || AuthPasswordField != "password" || AuthAPIKeyField != "api-key" {
		t.Errorf("field suffixes changed")
	}
	if got, want := EnvironmentKey("env-1", "var-2"), "env/env-1/var-2"; got != want {
		t.Errorf("EnvironmentKey = %q, want %q", got, want)
	}
}
