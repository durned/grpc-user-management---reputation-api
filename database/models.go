package database

type GetUser struct {
	Id        uint   `json:"id" db:"id"`
	FirstName string `json:"first_name" db:"first_name"`
	LastName  string `json:"last_name" db:"last_name"`
	Role      string `json:"role" db:"role"`
	Rating    int    `json:"rating"`
}
