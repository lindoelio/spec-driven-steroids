package accounts

import "database/sql"

type Store struct{ db *sql.DB }

func (s *Store) CreateUser(email, name string) (int64, error) {
	var id int64
	err := s.db.QueryRow("INSERT INTO users (email, display_name) VALUES ($1, $2) RETURNING id", email, name).Scan(&id)
	return id, err
}
