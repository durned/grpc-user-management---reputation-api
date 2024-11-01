package database

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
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
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	// voter exists, but the same cannot be said for the one getting voted
	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL);`, uid).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return models.ErrBackend
	}

	if !exiUser {
		return echo.NewHTTPError(http.StatusNotFound, "target of the vote does not exist")
	}

	var lastUpd sql.NullTime
	if err = tx.QueryRow(`SELECT MAX(updated_at) FROM user_votes WHERE voter_id = $1;`, voterId).Scan(&lastUpd); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not execute a query in user_votes: %v", err))
		return models.ErrBackend
	}

	if !lastUpd.Valid {
		lastUpd.Time = time.Unix(0, 0)
	}

	if !(time.Now().UTC().Sub(lastUpd.Time) > time.Minute) {
		return echo.ErrTooManyRequests
	}

	if _, err = tx.Exec(`INSERT INTO user_votes (user_id, vote, voter_id, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW())`, uid, vote, voterId); err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // Unique violation code
			return echo.NewHTTPError(http.StatusConflict, "you have already voted for this user")
		}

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
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	var res sql.Result
	if res, err = tx.Exec(`DELETE FROM user_votes WHERE user_id = $1 AND voter_id = $2;`, uid, voterId); err != nil {
		logger.Custom.Error(fmt.Sprintf("error deleting row from users table: %v", err))
		return models.ErrBackend
	}

	var num int64
	if num, err = res.RowsAffected(); err != nil {
		logger.Custom.Error(fmt.Sprintf("unexpected error occured: %v", err))
		return models.ErrBackend
	} else {
		if num == 0 {
			return echo.NewHTTPError(http.StatusNotFound, "you have not voted for this user")
		}
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return models.ErrBackend
	}

	return nil
}
