package service

import (
	"fmt"

	"3/database"
)

type testUser struct {
	Email   string
	Pass    string
	Profile *database.GetUser
}

var firstUser = testUser{Email: "first@test.grpc", Pass: "TestPa55!", Profile: &database.GetUser{
	Id:        1,
	FirstName: "Valerijs",
	LastName:  "Valerijs",
	Role:      "user",
	Rating:    0,
}}

var changes = fmt.Sprintf("first_name: %s --> %s", firstUser.Profile.FirstName, "Valera")
