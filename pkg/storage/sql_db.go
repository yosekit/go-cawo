package storage

import "database/sql"

// SQLDB возвращает *sql.DB для PostgreSQL-хранилища; иначе nil.
func SQLDB(s Storage) *sql.DB {
	if p, ok := s.(*PostgresStorage); ok {
		return p.db
	}
	return nil
}
