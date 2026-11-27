package store

import (
	"slices"
	"strings"
	"sync"

	"kaboard/internal/model"
)

type Users struct {
	mu    sync.Mutex
	path  string
	users []model.User
}

func OpenUsers(path string) (*Users, error) {
	u := &Users{path: path}
	return u, readJSON(path, &u.users)
}

func (u *Users) All() []model.User {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]model.User{}, u.users...)
}

func (u *Users) Get(name string) (model.User, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if i := u.index(name); i >= 0 {
		return u.users[i], true
	}
	return model.User{}, false
}

func (u *Users) Update(fn func([]model.User) ([]model.User, error)) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	next, err := fn(slices.Clone(u.users))
	if err != nil {
		return err
	}
	if err := writeJSON(u.path, next); err != nil {
		return err
	}
	u.users = next
	return nil
}

func (u *Users) index(name string) int {
	return slices.IndexFunc(u.users, func(x model.User) bool { return strings.EqualFold(x.Username, name) })
}
