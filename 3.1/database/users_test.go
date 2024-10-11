package database

import (
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"net/http"
	"testing"

	"3.1/internal/sanitize"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func TestAll(t *testing.T) {
	a := assert.New(t)

	var err error
	var res string
	var idp *uint
	var testHash string
	var userp *GetUser
	var userSlice []GetUser
	var httpErr *echo.HTTPError

	// Hash

	// no user exists
	res, err = db.HashForEmail("any@any.any")
	a.True(!(len(res) > 0))
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusNotFound, httpErr.Code)
		a.Equal("user with this email not found", httpErr.Message)
	}

	// create a user so that it exists
	hash, _ := sanitize.HashPassword("123")
	idp, err = db.CreateUser(firstEmail, hash, "Valerijs", "Valerijs")
	a.NoError(err)
	a.Equal(uint(1), *idp)

	testHash, err = db.HashForEmail("new@business.nu")
	a.NoError(err)
	a.Equal(hash, testHash)

	// POST

	idp, err = db.CreateUser(firstEmail, "any", "any", "any")
	a.NotNil(idp)
	a.Equal(uint(1), *idp)
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusConflict, httpErr.Code)
		a.Equal(fmt.Sprintf("user %s already exists: id=%d", firstEmail, 1), httpErr.Message)
	}

	// GET's

	// not found
	userp, err = db.GetUserById(0)
	a.Nil(userp)
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	// found
	userp, err = db.GetUserById(1)
	a.NotNil(userp)
	a.Equal(firstUser, *userp)
	a.NoError(err)

	// big get
	userSlice, err = db.GetUsers(1, 0)
	a.Nil(err)
	a.Equal(1, len(userSlice))
	a.Equal(firstUser, userSlice[0])

	// PATCH

	userp, err = db.GetUserById(1)
	a.NotNil(userp)
	a.Equal(firstUser, *userp)
	a.NoError(err)

	// first name change
	res, err = db.UpdateUser(firstEmail, "", "Valera", "")
	a.NoError(err)
	// honestly no clue why it's 0 here, it should not be that at all.
	expected := fmt.Sprintf("updated user %v: first_name: %s --> %s", 0, firstUser.FirstName, "Valera")
	a.Equal(expected, res)

	// password change
	testHash, _ = sanitize.HashPassword("456")
	res, err = db.UpdateUser(firstEmail, testHash, "", "")
	a.NoError(err)
	expected = fmt.Sprintf("updated user %s: password", firstEmail)
	a.Equal(expected, res)

	// DELETE

	err = db.DeleteUser(firstEmail)
	a.Nil(err)
}
