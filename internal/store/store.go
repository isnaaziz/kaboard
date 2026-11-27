package store

import (
	"slices"
	"sync"

	"kaboard/internal/model"
	"kaboard/internal/secret"
)

type Store struct {
	mu       sync.Mutex
	path     string
	box      *secret.Box
	clusters []model.ClusterConfig
}

func Open(path string, box *secret.Box) (*Store, error) {
	s := &Store{path: path, box: box}
	var stored []model.ClusterConfig
	if err := readJSON(path, &stored); err != nil {
		return nil, err
	}
	plaintext := false
	var openErr error
	for _, c := range stored {
		s.clusters = append(s.clusters, c.MapSecrets(func(v string) string {
			plain, wasPlain, err := box.Open(v)
			plaintext = plaintext || wasPlain
			openErr = cmpErr(openErr, err)
			return plain
		}))
	}
	if openErr != nil {
		return nil, openErr
	}
	if plaintext {
		return s, s.persist(s.clusters)
	}
	return s, nil
}

func (s *Store) All() []model.ClusterConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]model.ClusterConfig{}, s.clusters...)
}

func (s *Store) Put(original string, c model.ClusterConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := slices.Clone(s.clusters)
	if i := s.index(original); i >= 0 {
		next[i] = c
	} else {
		next = append(next, c)
	}
	return s.persist(next)
}

func (s *Store) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(name)
	if i < 0 {
		return nil
	}
	return s.persist(slices.Delete(slices.Clone(s.clusters), i, i+1))
}

func (s *Store) index(name string) int {
	return slices.IndexFunc(s.clusters, func(c model.ClusterConfig) bool { return c.Name == name })
}

func (s *Store) persist(clusters []model.ClusterConfig) error {
	sealed := make([]model.ClusterConfig, len(clusters))
	var sealErr error
	for i, c := range clusters {
		sealed[i] = c.MapSecrets(func(v string) string {
			enc, err := s.box.Seal(v)
			sealErr = cmpErr(sealErr, err)
			return enc
		})
	}
	if sealErr != nil {
		return sealErr
	}
	if err := writeJSON(s.path, sealed); err != nil {
		return err
	}
	s.clusters = clusters
	return nil
}

func cmpErr(current, next error) error {
	if current != nil {
		return current
	}
	return next
}
