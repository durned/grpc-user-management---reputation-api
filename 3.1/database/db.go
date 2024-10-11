////go:build !test

package database

import (
	"github.com/jmoiron/sqlx"
)

type MyDB struct {
	db *sqlx.DB
	// Tables map[string]struct{}
}

type MyDatabase interface {
	HashForEmail(email string) (string, error)
	CreateUser(email string, passwordHash string, fName string, lName string) (*uint, error)
	GetUsers(limit int, offset int) ([]GetUser, error)
	GetUserById(id uint64) (*GetUser, error)
	UpdateUser(email string, newPassHash string, fName string, lName string) (string, error)
	DeleteUser(email string) error
}
