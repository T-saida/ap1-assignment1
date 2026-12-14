package catalog

import (
	"errors"
	"fmt"
	"strings"
)

const (
	minYear = 1450
	maxYear = 2026
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]Book),
		nextID: 1,
	}
}

func copyTags(src []string) []string {
	if len(src) == 0 {
		return nil
	}
	dst := make([]string, len(src))
	for i := 0; i < len(src); i++ {
		dst[i] = src[i]
	}
	return dst
}

func (m *MemoryStore) Add(b Book) (int, error) {
	if strings.TrimSpace(b.Title) == "" {
		return 0, errors.New("add: title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return 0, errors.New("add: author must not be empty")
	}
	if b.Year < minYear || b.Year > maxYear {
		return 0, fmt.Errorf("add: year must be between %d and %d", minYear, maxYear)
	}

	id := m.nextID
	m.nextID++

	bookCopy := b
	bookCopy.ID = id
	bookCopy.Tags = copyTags(b.Tags)
	bookCopy.Available = true

	m.books[id] = bookCopy
	return id, nil
}

func (m *MemoryStore) Get(id int) (Book, error) {
	b, ok := m.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	b.Tags = copyTags(b.Tags)
	return b, nil
}

func (m *MemoryStore) List() []Book {
	result := make([]Book, 0, len(m.books))
	for id := 1; id < m.nextID; id++ {
		b, ok := m.books[id]
		if ok {
			b.Tags = copyTags(b.Tags)
			result = append(result, b)
		}
	}
	return result
}

func (m *MemoryStore) Update(b Book) error {
	if _, ok := m.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("update: title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("update: author must not be empty")
	}
	if b.Year < minYear || b.Year > maxYear {
		return fmt.Errorf("update: year must be between %d and %d", minYear, maxYear)
	}

	bookCopy := b
	bookCopy.Tags = copyTags(b.Tags)
	m.books[b.ID] = bookCopy
	return nil
}

func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(m.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(strings.TrimSpace(query))
	var found []Book

	for _, b := range s.List() {
		matched := strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q)

		for _, tag := range b.Tags {
			if strings.Contains(strings.ToLower(tag), q) {
				matched = true
			}
		}

		if matched {
			found = append(found, b)
		}
	}
	return found
}

func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			index[tag] = append(index[tag], b.ID)
		}
	}
	return index
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	b.Available = true
	return s.Update(b)
}
