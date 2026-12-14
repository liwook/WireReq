package secrets

import (
	"errors"

	"github.com/egoist/mygo"
)

// ErrNotFound reports that no value is stored under a key. It is distinct
// from a store that could not be reached or unlocked.
var ErrNotFound = errors.New("secrets: not found")

// Store reads and writes small secrets by key.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}

type service interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Delete(key string) error
}

type myGoService struct{}

func (myGoService) Get(key string) ([]byte, error)     { return mygo.Secrets.Get(key) }
func (myGoService) Set(key string, value []byte) error { return mygo.Secrets.Set(key, value) }
func (myGoService) Delete(key string) error            { return mygo.Secrets.Delete(key) }

// MyGoStore uses the desktop credential store through MyGo. The service is
// the app's identifier, as MyGo documents for Secrets.
type MyGoStore struct {
	service service
}

// NewMyGo returns the system credential store adapter.
func NewMyGo() *MyGoStore {
	return &MyGoStore{service: myGoService{}}
}

// Get returns the secret stored under key, or ErrNotFound.
func (s *MyGoStore) Get(key string) (string, error) {
	raw, err := s.service.Get(key)
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// Set stores value under key, replacing an existing value.
func (s *MyGoStore) Set(key, value string) error {
	return s.service.Set(key, []byte(value))
}

// Delete removes key. Deleting an absent key is not an error.
func (s *MyGoStore) Delete(key string) error {
	return s.service.Delete(key)
}

var _ Store = (*MyGoStore)(nil)
