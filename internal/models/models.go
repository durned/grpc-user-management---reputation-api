package models

// tags "required" and "email" are built-in.
// other checks are basically len() comparisons
// and switch statements on built-in regex

type RegisterReq struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,my-passwords"`
	FirstName string `json:"first_name" validate:"required,max=16,alpha"`
	LastName  string `json:"last_name" validate:"required,max=16,alpha"`
}

type UpdateReq struct {
	Id        uint   `json:"id" validate:"gte=1"`
	Password  string `json:"password" validate:"my-passwords"`
	FirstName string `json:"first_name" validate:"max=16,alpha"`
	LastName  string `json:"last_name" validate:"max=16,alpha"`
	Role      string `json:"role" validate:"roles"`
}

type DeleteReq struct {
	Id uint `json:"id" validate:"gte=1"`
}

type VoteReq struct {
	Vote int `json:"vote" validate:"required,oneof=-1 1"`
}

const (
	USER  = "user"
	MODER = "moderator"
	ADMIN = "admin"

	GetUsersMaxLimit uint64 = 100
)
