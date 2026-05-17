package store

import (
	"fmt"
)

type Store struct {
	// Переменная для хранения сокращенных ссылок
	// Ключ - айди сокращенной ссылки
	// Значение - адрес полной большой ссылки
	links map[int]string
	size  int
}

func NewStore() *Store {
	return &Store{links: make(map[int]string), size: 0}
}

func (s *Store) AddLink(longLink string) {
	s.links[s.size+1] = longLink
	s.size++
}

func (s *Store) ListLinks() map[int]string {
	tmp := make(map[int]string)
	for k, v := range s.links {
		tmp[k] = v
	}

	return tmp
}

func (s *Store) GetLink(id int) (string, error) {
	link, ok := s.links[id]
	var err error = nil
	if !ok {
		txt := "Error! There is no link with this shortened ID"
		fmt.Println(txt)
		err := ErrNoSuchID
		return "", err
	}
	return link, err
}

func (s *Store) GetSize() int {
	return s.size
}
