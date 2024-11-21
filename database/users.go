////go:build !test

package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"3/internal/logger"
	"3/internal/models"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

func (db *MyDB) HashForEmail(email string) (string, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return "", models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	var exiEmail bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL);`, email).Scan(&exiEmail); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not check if user %s exists: %v", email, err))
		return "", models.ErrBackend
	}

	if !exiEmail {
		return "", echo.NewHTTPError(http.StatusNotFound, "user with this email not found")
	}

	var passwordHash string
	if err = tx.QueryRow(`SELECT password_hash FROM users WHERE email = $1;`, email).Scan(&passwordHash); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not obtain password hash for email %s: %v", email, err))
		return "", models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return "", models.ErrBackend
	}

	return passwordHash, nil
}

func (db *MyDB) IdRoleForEmail(email string) (uint, string, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return 0, "", models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	// It is expected that this user exists,
	// since it is checked beforehand by Basic Auth
	var (
		id   uint
		role string
	)

	if err = tx.QueryRow(`SELECT id, role FROM users WHERE email = $1;`, email).Scan(&id, &role); err != nil {
		logger.Custom.Error(fmt.Sprintf("error getting claims for user %s: %v", email, err))
		return 0, "", models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return 0, "", models.ErrBackend
	}

	return id, role, nil
}

func (db *MyDB) GetUserByEmail(email string) (*GetUser, error) {
	var user GetUser

	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE email = $1);`, email).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return nil, models.ErrBackend
	}

	if !exiUser {
		return nil, echo.ErrNotFound
	}

	if err = tx.Get(&user, `SELECT id, first_name, last_name, role FROM users WHERE email = $1;`, email); err != nil {
		logger.Custom.Error(fmt.Sprintf("error getting a row from users table: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.QueryRow(`SELECT COALESCE(SUM(vote), 0) FROM user_votes WHERE user_id = $1;`, user.Id).Scan(&user.Rating); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not calculate rating in user_votes table: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	return &user, nil
}

func (db *MyDB) CreateUser(email string, passwordHash string, fName string, lName string) (*uint, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	// Duplicate check

	var exiEmail bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL);`, email).Scan(&exiEmail); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not check if user %s exists: %v", email, err))
		return nil, models.ErrBackend
	}

	if exiEmail {
		var id uint
		if err = tx.QueryRow(`SELECT id FROM users WHERE email = $1;`, email).Scan(&id); err != nil {
			logger.Custom.Error(fmt.Sprintf("error getting id from users table: %v", err))
			return nil, models.ErrBackend
		}

		return &id, echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("user %s already exists: id=%d", email, id))
	}

	// Account creation

	createUserQuery := `INSERT INTO users (email, password_hash, first_name, last_name, role, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'user', NOW(), NOW())
RETURNING id;`

	var id uint
	if err = tx.QueryRow(createUserQuery, email, passwordHash, fName, lName).Scan(&id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error creating a user: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	return &id, nil
}

func (db *MyDB) GetUserById(id uint64) (*GetUser, error) {
	var user GetUser

	if db.redis != nil {
		resString, redisErr := db.redis.Get(db.ctx, fmt.Sprintf("users:%d", id)).Result()
		if redisErr != nil {
			if !errors.Is(redisErr, redis.Nil) {
				logger.Custom.Error(fmt.Sprintf("redis error: %v", redisErr))
			}
		} else {
			if err := json.Unmarshal([]byte(resString), &user); err != nil {
				logger.Custom.Error(fmt.Sprintf("error json decoding: %v", err))
			} else {
				logger.Custom.Info(fmt.Sprintf("loaded user %d from cache", id))
				return &user, nil
			}
		}
	}

	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1);`, id).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return nil, models.ErrBackend
	}

	if !exiUser {
		return nil, echo.ErrNotFound
	}

	if err = tx.Get(&user, `SELECT id, first_name, last_name, role FROM users WHERE id = $1;`, id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error getting a row from users table: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.QueryRow(`SELECT COALESCE(SUM(vote), 0) FROM user_votes WHERE user_id = $1;`, id).Scan(&user.Rating); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not calculate rating in user_votes table: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	if db.redis != nil {
		var userEncoded []byte
		if userEncoded, err = json.Marshal(user); err != nil {
			logger.Custom.Error(fmt.Sprintf("error json encoding: %v", err))
			logger.Custom.Error("failed to cache a user")
			return &user, nil
		}

		if redisErr := db.redis.Set(db.ctx, fmt.Sprintf("users:%d", id), string(userEncoded), time.Minute).Err(); redisErr != nil {
			logger.Custom.Error(fmt.Sprintf("failed to cache a user: %v", err))
			return &user, nil
		}

		logger.Custom.Info(fmt.Sprintf("successfully cached a user profile: %d", id))
	}

	return &user, nil
}

func (db *MyDB) GetUsers(limit uint64, offset uint64) ([]GetUser, error) {
	var users []GetUser

	if db.redis != nil {
		resString, redisErr := db.redis.Get(db.ctx, fmt.Sprintf("users:limit%d_offset%d", limit, offset)).Result()
		if redisErr != nil {
			if !errors.Is(redisErr, redis.Nil) {
				logger.Custom.Error(fmt.Sprintf("redis error: %v", redisErr))
			}
		} else {
			if err := json.Unmarshal([]byte(resString), &users); err != nil {
				logger.Custom.Error(fmt.Sprintf("error json decoding: %v", err))
			} else {
				logger.Custom.Info("loaded a page from cache")
				return users, nil
			}
		}

	}

	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	query := `SELECT id, first_name, last_name, role FROM users
WHERE deleted_at IS NULL
ORDER BY id LIMIT $1 OFFSET $2;`

	if err = db.db.Select(&users, query, limit, offset); err != nil {
		logger.Custom.Error("error getting users table")
		return nil, models.ErrBackend
	}

	for i := range users {
		if err = tx.QueryRow(`SELECT COALESCE(SUM(vote), 0) FROM user_votes WHERE user_id = $1;`, users[i].Id).Scan(&users[i].Rating); err != nil {
			logger.Custom.Error(fmt.Sprintf("could not calculate rating in user_votes table: %v", err))
			return nil, models.ErrBackend
		}
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	if db.redis != nil {
		var res []byte
		if res, err = json.Marshal(users); err != nil {
			logger.Custom.Error(fmt.Sprintf("error json encoding: %v", err))
			logger.Custom.Error("failed to cache all users")
			return users, nil
		}

		if redisErr := db.redis.Set(db.ctx, fmt.Sprintf("users:limit%d_offset%d", limit, offset), string(res), time.Minute).Err(); redisErr != nil {
			logger.Custom.Error(fmt.Sprintf("failed to cache all users: %v", err))
			return users, nil
		}

		logger.Custom.Info(fmt.Sprintf("successfully cached a page"))

	}

	return users, nil
}

func (db *MyDB) UpdateUser(id uint, newPassHash string, fName string, lName string, role string) (string, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return "", models.ErrBackend
	}

	defer func() {
		if err != nil {
			if err = tx.Rollback(); err != nil {
				logger.Custom.Error(fmt.Sprintf("rolling back a transaction failed: %v", err))
			}
		}
	}()

	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL);`, id).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return "", models.ErrBackend
	}

	if !exiUser {
		return "", echo.ErrNotFound
	}

	var prior GetUser
	if err = tx.Get(&prior, `SELECT id, first_name, last_name, role FROM users WHERE id = $1;`, id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error getting a row from users table: %v", err))
		return "", models.ErrBackend
	}

	log := fmt.Sprintf("updated user %d: ", id)

	// store the SQL parts and parameters
	var (
		updCols    []string
		setClauses []string
		params     []interface{}
		paramIndex = 1
	)

	if newPassHash != "" {
		setClauses = append(setClauses, fmt.Sprintf("password_hash = $%d", paramIndex))
		params = append(params, newPassHash)
		paramIndex++
		updCols = append(updCols, "password")
	}
	if fName != "" {
		setClauses = append(setClauses, fmt.Sprintf("first_name = $%d", paramIndex))
		params = append(params, fName)
		paramIndex++
		updCols = append(updCols, fmt.Sprintf("first_name: %s --> %s", prior.FirstName, fName))
	}
	if lName != "" {
		setClauses = append(setClauses, fmt.Sprintf("last_name = $%d", paramIndex))
		params = append(params, lName)
		paramIndex++
		updCols = append(updCols, fmt.Sprintf("last_name: %s --> %s", prior.LastName, lName))
	}
	if role != "" {
		setClauses = append(setClauses, fmt.Sprintf("role = $%d", paramIndex))
		params = append(params, role)
		paramIndex++
		updCols = append(updCols, fmt.Sprintf("role: %s --> %s", prior.Role, role))
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	params = append(params, id)
	// join the SET clauses with commas
	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), paramIndex)

	if _, err = db.db.Exec(query, params...); err != nil {
		logger.Custom.Error(fmt.Sprintf("error updating users table: %v", err))
		return "", models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return "", models.ErrBackend
	}

	return log + strings.Join(updCols, "; "), nil
}

func (db *MyDB) DeleteUser(id uint) error {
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

	// existence check
	var exiUser bool
	if err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL);`, id).Scan(&exiUser); err != nil {
		logger.Custom.Error(fmt.Sprintf("could not check if user %d exists: %v", id, err))
		return models.ErrBackend
	}

	if !exiUser {
		return echo.ErrNotFound
	}

	if _, err = tx.Exec(`UPDATE users SET deleted_at = NOW() WHERE id = $1;`, id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error deleting row from users table: %v", err))
		return models.ErrBackend
	}

	// Delete the votes
	if _, err = tx.Exec(`DELETE FROM user_votes WHERE user_id = $1;`, id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error deleting rows connected to a user: %v", err))
		return models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return models.ErrBackend
	}

	return nil
}

/*

func listTables(db *sqlx.DB) (map[string]struct{}, error) {
	rows, err := db.Query(`SELECT tablename FROM pg_catalog.pg_tables WHERE schemaname = 'public'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := make(map[string]struct{})
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, err
		}
		tables[tableName] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

func (db *MyDB) ExistsID(table string, id string) (bool, error) {
	if _, ok := db.Tables[table]; !ok {
		return false, errors.New("invalid table name")
	}

	var exi bool
	var existsIdQuery = `SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1);`
	err := db.db.QueryRow(fmt.Sprintf(existsIdQuery, table), id).Scan(&exi)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}

	return exi, nil
}

*/
