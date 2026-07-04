package album

import "fmt"

type Store struct {
	albums []Album
}

func NewStore(seed []Album) *Store {
	return &Store{albums: seed}
}

func (s *Store) All() []Album {
	return s.albums
}

func (s *Store) Get(id string) (Album, bool) {
	for _, a := range s.albums {
		if a.ID == id {
			return a, true
		}
	}
	return Album{}, false
}

func (s *Store) Create(a Album) Album {
	if a.ID == "" {
		a.ID = fmt.Sprintf("%d", len(s.albums)+1)
	}
	s.albums = append(s.albums, a)
	return a
}

func (s *Store) Delete(id string) (Album, bool) {
	for i, a := range s.albums {
		if a.ID == id {
			s.albums = append(s.albums[:i], s.albums[i+1:]...)
			return a, true
		}
	}
	return Album{}, false
}
