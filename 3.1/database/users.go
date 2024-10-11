////go:build !test

package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"3.1/internal/logger"
	"3.1/internal/models"

	"github.com/labstack/echo/v4"
)

// Some QueryRow()'s returning a profile ID might have to be replaced
// if structure allows for multiple profiles

func (db *MyDB) HashForEmail(email string) (string, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return "", models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var exiEmail bool
	err = tx.QueryRow(existsUserQuery, email).Scan(&exiEmail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Custom.Error(fmt.Sprintf("could not check if user %s exists: %v", email, err))
		return "", models.ErrBackend
	}

	if !exiEmail {
		return "", echo.NewHTTPError(http.StatusNotFound, "user with this email not found")
	}

	HashForEmailQuery := `SELECT password_hash FROM users WHERE email = $1;`
	var passwordHash string
	err = tx.QueryRow(HashForEmailQuery, email).Scan(&passwordHash)
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("could not obtain password hash for email %s: %v", email, err))
		return "", models.ErrBackend
	}

	err = tx.Commit()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return "", models.ErrBackend
	}

	return passwordHash, nil
}

func (db *MyDB) CreateUser(email string, passwordHash string, fName string, lName string) (*uint, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Duplicate check

	var exiEmail bool
	err = tx.QueryRow(existsUserQuery, email).Scan(&exiEmail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logger.Custom.Error(fmt.Sprintf("could not check if user %s exists: %v", email, err))
		return nil, models.ErrBackend
	}

	idForEmailQuery := `SELECT id FROM users WHERE email = $1;`

	if exiEmail {
		var id uint
		if err = tx.QueryRow(idForEmailQuery, email).Scan(&id); err != nil {
			logger.Custom.Error(fmt.Sprintf("error getting id from users table: %v", err))
			return nil, models.ErrBackend
		}

		return &id, echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("user %s already exists: id=%d", email, id))
	}

	// Account creation

	createUserQuery := `INSERT INTO users (email, password_hash, first_name, last_name, created_at, updated_at)
VALUES ($1, $2, $3, $4, NOW(), NOW())
RETURNING id;`

	var id uint
	if err = tx.QueryRow(createUserQuery, email, passwordHash, fName, lName).Scan(&id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error creating a user: %v", err))
		return nil, models.ErrBackend
	}

	err = tx.Commit()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	return &id, nil
}

func (db *MyDB) GetUserById(id uint64) (*GetUser, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var exiProfile bool
	exiQuery := `SELECT EXISTS (SELECT 1 FROM users WHERE
id = $1 AND deleted_at IS NULL)`
	if err = tx.QueryRow(exiQuery, id).Scan(&exiProfile); err != nil {
		logger.Custom.Error(fmt.Sprintf("error checking row existence in users table: %v", err))
		return nil, models.ErrBackend
	}

	if !exiProfile {
		return nil, echo.NewHTTPError(http.StatusNotFound)
	}

	var profile GetUser
	query := `SELECT id, first_name, last_name FROM users WHERE id = $1`
	if err = tx.Get(&profile, query, id); err != nil {
		logger.Custom.Error(fmt.Sprintf("error getting a row from users table: %v", err))
		return nil, models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}

	return &profile, nil
}

func (db *MyDB) GetUsers(limit int, offset int) ([]GetUser, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return nil, models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	res := []GetUser{}
	query := `SELECT id, first_name, last_name FROM users
WHERE deleted_at IS NULL
ORDER BY id LIMIT $1 OFFSET $2`

	if err = db.db.Select(&res, query, limit, offset); err != nil {
		logger.Custom.Error("error getting users table")
		return nil, models.ErrBackend
	}

	if err = tx.Commit(); err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return nil, models.ErrBackend
	}
	return res, nil
}

func (db *MyDB) UpdateUser(email string, newPassHash string, fName string, lName string) (string, error) {
	tx, err := db.db.Beginx()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error beggining a transaction: %v", err))
		return "", models.ErrBackend
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	log := fmt.Sprintf("updated user %s: ", email)

	var prior GetUser
	if fName != "" || lName != "" {
		getPriorQuery := `SELECT id, first_name, last_name FROM users WHERE email = $1;`
		log = fmt.Sprintf("updated user %v: ", prior.Id)
		if err = tx.Get(&prior, getPriorQuery, email); err != nil {
			logger.Custom.Error(fmt.Sprintf("error getting a row from users table: %v", err))
			return "", models.ErrBackend
		}
	}

	updCols := []string{}

	// store the SQL parts and parameters
	setClauses := []string{}
	params := []interface{}{}
	paramIndex := 1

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

	setClauses = append(setClauses, "updated_at = NOW()")
	params = append(params, email)
	// join the SET clauses with commas
	query := fmt.Sprintf("UPDATE users SET %s WHERE email = $%d",
		strings.Join(setClauses, ", "), paramIndex)

	if _, err = db.db.Exec(query, params...); err != nil {
		logger.Custom.Error(fmt.Sprintf("error updating users table: %v", err))
		return "", models.ErrBackend
	}

	err = tx.Commit()
	if err != nil {
		logger.Custom.Error(fmt.Sprintf("error committing transaction: %v", err))
		return "", models.ErrBackend
	}

	return log + strings.Join(updCols, "; "), nil
}

func (db *MyDB) DeleteUser(email string) error {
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

	deleteAccQuery := `UPDATE users SET deleted_at = NOW() WHERE email = $1;`

	if _, err = tx.Exec(deleteAccQuery, email); err != nil {
		logger.Custom.Error(fmt.Sprintf("error deleting row from users table: %v", err))
		return models.ErrBackend
	}

	err = tx.Commit()
	if err != nil {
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
