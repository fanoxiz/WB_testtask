package stoplist

import (
	"sort"
	"sync"

	"wb_test/internal/domain"
)

type Store interface {
	Contains(word string) bool
	Add(word string) bool
	Remove(word string) bool
	List() []string
	Size() int
}

type Stoplist struct {
	mu    sync.RWMutex
	words map[string]struct{}
}

func New(initial []string) *Stoplist {
	s := &Stoplist{words: make(map[string]struct{})}
	for _, word := range initial {
		s.Add(word)
	}
	return s
}

func (s *Stoplist) Contains(word string) bool {
	if s == nil {
		return false
	}
	normalized := domain.NormalizeQuery(word)
	if normalized == "" {
		return false
	}

	s.mu.RLock()
	_, ok := s.words[normalized]
	s.mu.RUnlock()
	return ok
}

func (s *Stoplist) Add(word string) bool {
	if s == nil {
		return false
	}
	normalized := domain.NormalizeQuery(word)
	if normalized == "" {
		return false
	}

	s.mu.Lock()
	_, exists := s.words[normalized]
	if !exists {
		s.words[normalized] = struct{}{}
	}
	s.mu.Unlock()

	return !exists
}

func (s *Stoplist) Remove(word string) bool {
	if s == nil {
		return false
	}
	normalized := domain.NormalizeQuery(word)
	if normalized == "" {
		return false
	}

	s.mu.Lock()
	_, exists := s.words[normalized]
	if exists {
		delete(s.words, normalized)
	}
	s.mu.Unlock()

	return exists
}

func (s *Stoplist) List() []string {
	if s == nil {
		return nil
	}

	s.mu.RLock()
	items := make([]string, 0, len(s.words))
	for word := range s.words {
		items = append(items, word)
	}
	s.mu.RUnlock()

	sort.Strings(items)
	return items
}

func (s *Stoplist) Size() int {
	if s == nil {
		return 0
	}

	s.mu.RLock()
	size := len(s.words)
	s.mu.RUnlock()
	return size
}
