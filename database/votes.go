package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"3/internal/logger"
	"3/internal/models"

	"github.com/labstack/echo/v4"
)

func (db *MyDB) VoteUser(uid uint, vote int, voterId uint) error {
	if vote != -1 && vote != 1 {
		return echo.ErrBadRequest
	}

	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// checking only existing votes would allow for creation-deletion spam
	var lastUpd time.Time
	if err = tx.QueryRow(`SELECT MAX(updated_at) FROM user_votes WHERE voter_id = $1;`, voterId).Scan(&lastUpd); err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Custom.Error(fmt.Sprintf("could not execute a query in user_votes: %v", err))
		return models.ErrBackend
	} else if err == nil {
		if !(time.Now().UTC().Sub(lastUpd) > time.Minute) {
			return echo.ErrTooManyRequests
		}
	} // the only other option is that there are no rows yet

	// voter exists, but the same cannot be said for the one getting voted
	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL);`, uid).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return models.ErrBackend
	}

	if !exiUser {
		return echo.NewHTTPError(http.StatusNotFound, "target of the vote does not exist")
	}

	// vote existence check
	var exiVote bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM user_votes WHERE user_id = $1 AND voter_id = $2 AND deleted_at IS NULL);`, uid, voterId).Scan(&exiVote); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return models.ErrBackend
	}

	if exiVote {
		if _, err = tx.Exec(`UPDATE user_votes SET vote = $1, updated_at = NOW()
WHERE user_id = $2 AND voter_id = $3;`, vote, uid, voterId); err != nil {
			logger.Custom.Error(fmt.Sprintf("could not update user_votes: %v", err))
			return models.ErrBackend
		}

		return nil
	}

	if _, err = tx.Exec(`INSERT INTO user_votes (user_id, vote, voter_id)
VALUES ($1, $2, $3);`, uid, vote, voterId); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not insert a row into user_votes: %v", err))
		return models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return models.ErrBackend
	}

	return nil
}

func (db *MyDB) WithdrawVote(uid uint, voterId uint) error {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// vote existence check
	var exiVote bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM user_votes WHERE user_id = $1 AND voter_id = $2 AND deleted_at IS NULL);`, uid, voterId).Scan(&exiVote); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return models.ErrBackend
	}

	if !exiVote {
		return echo.NewHTTPError(http.StatusNotFound, "you have not voted for this user")
	}

	if _, err = tx.Exec(`UPDATE user_votes SET deleted_at = NOW() WHERE user_id = $1 AND voter_id = $2;`, uid, voterId); err != nil {
		logger.Custom.Error(fmt.Sprintf("error deleting row from users table: %v", err))
		return models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return models.ErrBackend
	}

	return nil
}
