package database

/*

https://gorm.io/docs/models.html#Conventions

type User struct {
	ID           uint
	Email        string
	PasswordHash string
	FirstName string
	LastName string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    sql.NullTime
}
*/

type GetUser struct {
	Id        uint   `json:"id" db:"id"`
	FirstName string `json:"first_name" db:"first_name"`
	LastName  string `json:"last_name" db:"last_name"`
}

const (
	existsUserQuery        = `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL);`
	firstEmail      string = "new@business.nu"
	// Internally in UTC anyway
	migrateUser string = `CREATE TABLE IF NOT EXISTS users (
id SERIAL PRIMARY KEY,
email TEXT UNIQUE NOT NULL,
password_hash TEXT NOT NULL,
first_name TEXT,
last_name TEXT,
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
deleted_at TIMESTAMPTZ);`
)

var (
	firstUser GetUser = GetUser{1, "Valerijs", "Valerijs"}
)
