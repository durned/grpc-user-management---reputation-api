////go:build !test

package database

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type MyDB struct {
	ctx   context.Context
	db    *sqlx.DB
	redis *redis.Client
	// Tables map[string]struct{}
}

type MyDatabase interface {
	HashForEmail(email string) (string, error)
	IdRoleForEmail(email string) (id uint, role string, err error)
	CreateUser(email string, passwordHash string, fName string, lName string) (*uint, error)
	GetUsers(limit int, offset int) ([]GetUser, error)
	GetUserById(id uint64) (*GetUser, error)
	UpdateUser(id uint, newPassHash string, fName string, lName string, role string) (string, error)
	DeleteUser(id uint) error
	VoteUser(uid uint, vote int, voterId uint) error
	WithdrawVote(uid uint, voterId uint) error
}
