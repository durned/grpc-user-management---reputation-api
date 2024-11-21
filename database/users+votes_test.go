package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"3/internal/models"
	"3/internal/sanitize"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

func TestAll(t *testing.T) {
	a := assert.New(t)

	var (
		err       error
		httpErr   *echo.HTTPError
		id        uint
		idp       *uint
		testHash  string
		res       string
		userp     *GetUser
		userSlice []GetUser
		idVoter   uint
	)

	// HASH

	// no user exists
	res, err = testDB.HashForEmail("any@any.any")
	a.True(!(len(res) > 0))
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusNotFound, httpErr.Code)
		a.Equal("user with this email not found", httpErr.Message)
	}

	// create a user so that it exists
	hash, _ := sanitize.HashPassword("123")
	idp, err = testDB.CreateUser(firstEmail, hash, firstUser.FirstName, firstUser.LastName)
	a.NoError(err)
	a.Equal(uint(1), *idp)

	testHash, err = testDB.HashForEmail("new@business.nu")
	a.NoError(err)
	a.Equal(hash, testHash)

	// MAKE ADMIN

	err = makeAdmin(firstUser.Id)
	a.NoError(err)

	err = makeAdmin(137)
	if a.Error(err) {
		a.Equal(errors.New("user not found"), err)
	}

	// 	ID ROLE

	id, res, err = testDB.IdRoleForEmail("new@business.nu")
	a.NoError(err)
	a.Equal(models.ADMIN, res)
	a.Equal(uint(1), id)

	// POST

	// 	conflict

	idp, err = testDB.CreateUser(firstEmail, "any", "any", "any")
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
	userp, err = testDB.GetUserByEmail("lalalala")
	a.Nil(userp)
	if a.True(errors.As(err, &httpErr)) {
		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	if userp, err = testDB.GetUserByEmail(firstEmail); a.NoError(err) {
		a.Equal(GetUser{
			Id:        firstUser.Id,
			FirstName: firstUser.FirstName,
			LastName:  firstUser.LastName,
			Role:      "admin",
			Rating:    firstUser.Rating,
		}, *userp)
	}

	// 	not found
	userp, err = testDB.GetUserById(0)
	a.Nil(userp)
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	// 	found
	firstUser.Role = "admin"
	userp, err = testDB.GetUserById(1)
	a.NotNil(userp)
	a.Equal(firstUser, *userp)
	a.NoError(err)

	var user GetUser
	resString, redisErr := testDB.redis.Get(testDB.ctx, fmt.Sprintf("users:%d", firstUser.Id)).Result()
	if a.Nil(redisErr) {
		if a.NoError(json.Unmarshal([]byte(resString), &user)) {
			a.Equal(user, firstUser)
		}
	}

	// big get
	var (
		limit  uint64 = 1
		offset uint64 = 0
	)
	userSlice, err = testDB.GetUsers(limit, offset)
	a.Nil(err)
	a.Equal(1, len(userSlice))
	a.Equal(firstUser, userSlice[0])

	if resString, redisErr = testDB.redis.Get(testDB.ctx, fmt.Sprintf("users:limit%d_offset%d", limit, offset)).Result(); a.Nil(redisErr) {
		if err = json.Unmarshal([]byte(resString), &userSlice); a.Nil(err) {
			a.Equal(1, len(userSlice))
			a.Equal(firstUser, userSlice[0])
		}
	}

	// PATCH

	// 	not found
	res, err = testDB.UpdateUser(0, "", "", "", "")
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)

		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	// 	change everything

	hash, _ = sanitize.HashPassword("456")
	res, err = testDB.UpdateUser(firstUser.Id, hash, "Valera", "Meladze", models.MODER)
	a.NoError(err)
	// honestly no clue why it can be 0 here
	expected := fmt.Sprintf("updated user %d: password; first_name: %s --> %s; last_name: %s --> %s; role: %s --> %s",
		firstUser.Id, firstUser.FirstName, "Valera", firstUser.LastName, "Meladze", models.ADMIN, models.MODER)
	a.Equal(expected, res)

	// DELETE

	// 	not found

	err = testDB.DeleteUser(0)
	if a.Error(err) {
		ok := errors.As(err, &httpErr)
		a.True(ok)
		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	err = testDB.DeleteUser(firstUser.Id)
	a.Nil(err)

	// ==================
	// votes.go tests
	// ==================

	// create a user so that it exists
	hash, _ = sanitize.HashPassword("123")
	idp, err = testDB.CreateUser("fresh@email.lol", hash, firstUser.FirstName, firstUser.LastName)
	a.NoError(err)
	a.Equal(uint(2), *idp)
	idVoter = *idp

	testHash, err = testDB.HashForEmail("fresh@email.lol")
	a.NoError(err)
	a.Equal(hash, testHash)

	// VoteUser

	// ========================
	// TEST: Invalid vote value
	// ========================
	t.Run("Invalid vote value", func(t *testing.T) {
		if err = testDB.VoteUser(0, 69, idVoter); a.Error(err) {
			a.True(errors.Is(err, echo.ErrBadRequest))
		}
	})

	// ================================
	// TEST: Vote target does not exist
	// ================================
	t.Run("Vote target does not exist", func(t *testing.T) {
		if err = testDB.VoteUser(999, -1, idVoter); a.Error(err) {
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusNotFound, httpErr.Code)
			a.Equal("target of the vote does not exist", httpErr.Message)
		}
	})

	// ===================
	// TEST: Make a vote
	// ===================
	t.Run("Make a vote", func(t *testing.T) {
		a.NoError(testDB.VoteUser(idVoter, 1, idVoter))
	})

	// ==================
	// TEST: Rate limit
	// ==================
	t.Run("Rate limit", func(t *testing.T) {
		if err = testDB.VoteUser(idVoter, 1, idVoter); a.Error(err) {
			a.True(errors.Is(err, echo.ErrTooManyRequests))
		}
	})

	// Withdraw vote

	// =========================
	// TEST: Vote does not exist
	// =========================
	t.Run("Vote does not exist", func(t *testing.T) {
		if err = testDB.WithdrawVote(999, idVoter); a.Error(err) {
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusNotFound, httpErr.Code)
			a.Equal("you have not voted for this user", httpErr.Message)
		}
	})

	// ===========================
	// TEST: Successful withdrawal
	// ===========================
	t.Run("Successful withdrawal", func(t *testing.T) {
		a.NoError(testDB.WithdrawVote(idVoter, idVoter))
	})

}
