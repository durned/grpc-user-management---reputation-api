package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"3/database"
	myjwt "3/internal/jwt"
	"3/internal/models"
	_ "3/internal/sanitize" // for init() to run

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestMyHandler_MyBasicAuth(t *testing.T) {
	a := assert.New(t)
	c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	mockDB.EXPECT().
		HashForEmail("dont@exist.wrld").
		Return("", echo.NewHTTPError(http.StatusNotFound, "user with this email not found")).
		Times(1)
	mockDB.EXPECT().
		HashForEmail("valid@gmail.com").
		Return("$2a$14$LpjdxEs1X7fQfcDjTO.LEOav6T6j5/zJMDwnNL.8QwmjxHttLUhri", nil).
		Times(2)

	type fields struct {
		db database.MyDatabase
	}
	type args struct {
		login    string
		password string
		c        echo.Context
	}
	tests := []struct {
		name        string
		fields      fields
		args        args
		want        bool
		wantErrCode int
		wantErrMsg  string
		wantData    bool
	}{
		{
			"empty login",
			fields{nil},
			args{
				"",
				"any",
				nil,
			},
			false,
			http.StatusBadRequest,
			"email field is empty",
			false,
		},
		{
			"empty password",
			fields{nil},
			args{
				"login",
				"",
				nil,
			},
			false,
			http.StatusBadRequest,
			"password field is empty",
			false,
		},
		{
			"unknown email",
			fields{mockDB},
			args{
				"dont@exist.wrld",
				"somepass",
				nil,
			},
			false,
			http.StatusNotFound,
			"user with this email not found",
			false,
		},
		{
			"valid email wrong pass",
			fields{mockDB},
			args{
				"valid@gmail.com",
				"invalid",
				nil,
			},
			false,
			-1,
			"",
			false,
		},
		{
			"success",
			fields{mockDB},
			args{
				"valid@gmail.com",
				"aA1!1234",
				c,
			},
			true,
			-1,
			"",
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewMyHandler(tt.fields.db)

			got, err := h.MyBasicAuth(tt.args.login, tt.args.password, tt.args.c)
			if err != nil {
				var httpErr *echo.HTTPError
				ok := errors.As(err, &httpErr)
				if a.True(ok) {
					a.Equal(tt.wantErrCode, httpErr.Code)
					a.Equal(tt.wantErrMsg, httpErr.Message)
				}
			}

			a.Equalf(tt.want, got, "MyBasicAuth(%v, %v, %v)", tt.args.login, tt.args.password, tt.args.c)
			if tt.wantData {
				a.Equal("valid@gmail.com", c.Get("email").(string))
			}
		})
	}
}

func TestLoginHandler(t *testing.T) {
	var (
		err      error
		httpErr  *echo.HTTPError
		response map[string]interface{}
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	fakeMail, realMail := "any@generic.email", "real@gmail.com"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// invalid role
	mockDB.EXPECT().
		IdRoleForEmail(fakeMail).
		Return(uint(0), "I am a role", nil).
		Times(1)
	// valid role
	mockDB.EXPECT().
		IdRoleForEmail(realMail).
		Return(uint(1), "admin", nil).
		Times(1)

	h := NewMyHandler(mockDB)

	req := httptest.NewRequest(http.MethodGet, "/users/login", nil)
	ctx := e.NewContext(req, rec)
	ctx.Set("email", fakeMail)

	if err = h.Login()(ctx); a.Error(err) {
		a.True(errors.As(err, &httpErr))

		a.Equal("invalid role", httpErr.Message)
		a.Equal(http.StatusBadRequest, httpErr.Code)
	}

	// Reset

	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	ctx.Set("email", realMail)

	if a.NoError(h.Login()(ctx)) {
		if a.NoError(json.Unmarshal(rec.Body.Bytes(), &response)) {
			a.Equal(http.StatusOK, rec.Code)

			token, _ := myjwt.GenerateJWT(1, "admin")
			a.Equal(token, response["token"])
		}
	}
}

func TestCreateUser(t *testing.T) {
	var (
		id       uint = 1
		httpErr  *echo.HTTPError
		response map[string]interface{}
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	emailNew := "test@test.com"
	emailSame := "duplicate@test.com"

	fName := "Alan"
	lName := "Turing"
	pass := "TestPa55word!"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// Created
	mockDB.EXPECT().
		CreateUser(emailNew, gomock.Any(), fName, lName).
		Return(&id, nil).
		Times(1)
	// Duplicate
	mockDB.EXPECT().
		CreateUser(emailSame, gomock.Any(), fName, lName).
		Return(&id, echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("user %s already exists: id=%d", emailSame, id))).
		Times(1)

	h := NewMyHandler(mockDB)

	payload := fmt.Sprintf(`{"email": "%s", "password": "%s", "first_name": "%s", "last_name": "%s"}`, emailNew, pass, fName, lName)
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx := e.NewContext(req, rec)
	if a.NoError(h.CreateUser()(ctx)) {
		a.Equal(http.StatusCreated, rec.Code)

		// parse the JSON response
		if a.NoError(json.Unmarshal(rec.Body.Bytes(), &response)) {
			// verify the id
			a.Equal(float64(id), response["id"]) // Note: JSON numbers are parsed as float64
		}
	}

	// Reset
	rec = httptest.NewRecorder()

	payload = fmt.Sprintf(`{"email": "%s", "password": "%s", "first_name": "%s", "last_name": "%s"}`, emailSame, pass, fName, lName)
	req = httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)

	if err := h.CreateUser()(ctx); a.Error(err) {
		// check that the error is of type *echo.HTTPError
		a.True(errors.As(err, &httpErr))
		a.Equal(http.StatusConflict, httpErr.Code)
		a.Equal(fmt.Sprintf("user %s already exists: id=%d", emailSame, id), httpErr.Message)
	}
}

func TestGetUsers(t *testing.T) {
	var (
		users    []database.GetUser
		err      error
		sliceTen []database.GetUser
		totalSix []database.GetUser
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	for i := 0; i < 10; i++ {
		sliceTen = append(sliceTen, database.GetUser{})
	}

	for i := 0; i < 3; i++ {
		totalSix = append(totalSix, database.GetUser{})
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// Defaults
	mockDB.EXPECT().
		GetUsers(models.GetUsersMaxLimit, uint64(0)).
		Return(sliceTen, nil).
		Times(1)
	// Set
	mockDB.EXPECT().
		GetUsers(uint64(3), uint64(3)).
		Return(totalSix, nil).
		Times(1)

	h := NewMyHandler(mockDB)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	ctx := e.NewContext(req, rec)

	if a.NoError(h.GetUsers()(ctx)) {
		a.Equal(http.StatusOK, rec.Code)

		if a.NoError(json.Unmarshal(rec.Body.Bytes(), &users)) {
			// that's basically it
			a.Len(users, 10)
		}
	}

	// reset
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/users?page=2&limit=3", nil)
	ctx = e.NewContext(req, rec)
	ctx.SetParamNames("page")
	ctx.SetParamValues("2")
	ctx.SetParamNames("limit")
	ctx.SetParamValues("3")

	if a.NoError(h.GetUsers()(ctx)) {
		a.Equal(http.StatusOK, rec.Code)

		if err = json.Unmarshal(rec.Body.Bytes(), &users); a.NoError(err) {
			// that's basically it
			a.Len(users, 3)
		}
	}
}

func TestGetUserById(t *testing.T) {
	var (
		err     error
		httpErr *echo.HTTPError
		unknown uint64 = 37
		known   uint64 = 63
		user    database.GetUser
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	someProfile := database.GetUser{Id: uint(known), FirstName: "Lee", LastName: "Oswald", Role: "user", Rating: 10}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// not found
	mockDB.EXPECT().
		GetUserById(unknown).
		Return(nil, echo.NewHTTPError(http.StatusNotFound)).
		Times(1)
	// OK
	mockDB.EXPECT().
		GetUserById(known).
		Return(&someProfile, nil).
		Times(1)

	h := NewMyHandler(mockDB)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d", unknown), nil)
	ctx := e.NewContext(req, rec)
	ctx.SetParamNames("id")
	ctx.SetParamValues(fmt.Sprintf("%d", unknown))

	if err = h.GetUserById()(ctx); a.Error(err) {
		a.True(errors.As(err, &httpErr))
		a.Equal(http.StatusNotFound, httpErr.Code)
	}

	// reset
	rec = httptest.NewRecorder()

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d", known), nil)
	ctx = e.NewContext(req, rec)
	ctx.SetParamNames("id")
	ctx.SetParamValues(fmt.Sprintf("%d", known))

	if a.NoError(h.GetUserById()(ctx)) {
		a.Equal(http.StatusOK, rec.Code)

		if a.NoError(json.Unmarshal(rec.Body.Bytes(), &user)) {
			a.Equal(user, someProfile)
		}
	}
}

func TestUpdateUser(t *testing.T) {
	// Setup
	var (
		err      error
		httpErr  *echo.HTTPError
		response map[string]interface{}
		resSelf  = "updated user 1: first_name: Some --> Valera"
		resOther = "updated user 2: role: user --> admin"
		// JWT token for user self-update
		selfUpdateToken = jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   2,
			Role: models.USER,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
		// JWT token for admin
		adminToken = jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   2,
			Role: models.ADMIN,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	// Mock database setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)

	mockDB.EXPECT().
		UpdateUser(uint(2), gomock.Any(), "Valera", gomock.Any(), gomock.Any()).
		Return(resSelf, nil).
		Times(1)
	mockDB.EXPECT().
		UpdateUser(uint(1), gomock.Any(), gomock.Any(), gomock.Any(), models.ADMIN).
		Return(resOther, nil).
		Times(1)

	h := NewMyHandler(mockDB)

	// ============================
	// TEST: Missing Token
	// ============================
	t.Run("Missing JWT Token", func(t *testing.T) {
		payload := `{"id": 69, "role": "user"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		// Not setting "user" in context, simulating missing JWT token
		if err = h.UpdateUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))
			a.Equal(http.StatusBadRequest, httpErr.Code)
			a.Equal("jwt token missing or invalid", httpErr.Message)
		}
	})

	// ============================
	// TEST: User Changing Own Role
	// ============================
	t.Run("User Lifting Privileges", func(t *testing.T) {
		payload := `{"id": 1, "role": "admin"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()

		// JWT token for user trying to change their own role to admin
		selfUserToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   1,
			Role: models.USER,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
		ctx := e.NewContext(req, rec)
		ctx.Set("user", selfUserToken)

		if err = h.UpdateUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))
			a.Equal(http.StatusUnauthorized, httpErr.Code)
			a.Equal("insufficient privileges", httpErr.Message)
		}
	})

	// ==================================
	// TEST: Moderator Lifting Privileges
	// ==================================
	t.Run("Moderator Lifting Privileges", func(t *testing.T) {
		payload := `{"id": 1, "role": "admin"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()

		// JWT token for moderator trying to change role to admin
		moderatorToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   1,
			Role: models.MODER,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
		ctx := e.NewContext(req, rec)
		ctx.Set("user", moderatorToken)

		if err = h.UpdateUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))
			a.Equal(http.StatusUnauthorized, httpErr.Code)
			a.Equal("insufficient privileges", httpErr.Message)
		}
	})

	// =================================
	// TEST: Successful User Self Update
	// =================================
	t.Run("User Updates Own Info", func(t *testing.T) {
		payload := `{"id": 2, "first_name": "Valera"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()

		ctx := e.NewContext(req, rec)
		ctx.Set("user", selfUpdateToken)

		if a.NoError(h.UpdateUser()(ctx)) {
			if a.NoError(json.Unmarshal(rec.Body.Bytes(), &response)) {
				a.Equal(http.StatusOK, rec.Code)
				a.Equal(resSelf, response["changes"])
			}
		}
	})

	// ===================================
	// TEST: User Tries to Edit Other User
	// ===================================
	t.Run("User Editing Another User", func(t *testing.T) {
		payload := `{"id": 1, "first_name": "NewName"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()

		ctx := e.NewContext(req, rec)
		ctx.Set("user", selfUpdateToken) // user 2 tries to edit user 1

		if err = h.UpdateUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))
			a.Equal(http.StatusUnauthorized, httpErr.Code)
			a.Equal("insufficient privileges", httpErr.Message)
		}
	})

	// ===================================
	// TEST: Admin Changes User's Password
	// ===================================
	t.Run("Admin Changing User's Password", func(t *testing.T) {
		payload := `{"id": 1, "password": "0nlyIknow!"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()

		ctx := e.NewContext(req, rec)
		ctx.Set("user", adminToken)

		if err = h.UpdateUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))
			a.Equal(http.StatusUnauthorized, httpErr.Code)
			a.Equal("insufficient privileges", httpErr.Message)
		}
	})

	// ============================
	// TEST: Admin Promotes User
	// ============================
	t.Run("Admin Promotes User", func(t *testing.T) {
		payload := `{"id": 1, "role": "admin"}`
		req := httptest.NewRequest(http.MethodPatch, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		rec = httptest.NewRecorder()
		ctx := e.NewContext(req, rec)
		ctx.Set("user", adminToken)

		if a.NoError(h.UpdateUser()(ctx)) {
			if a.NoError(json.Unmarshal(rec.Body.Bytes(), &response)) {
				a.Equal(http.StatusOK, rec.Code)
				a.Equal(resOther, response["changes"])
			}
		}
	})
}

func TestDeleteUser(t *testing.T) {
	var (
		err     error
		httpErr *echo.HTTPError
		payload string
		req     *http.Request
	)

	a := assert.New(t)
	e := echo.New()
	rec := httptest.NewRecorder()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)

	mockDB.EXPECT().
		DeleteUser(uint(1)).
		Return(nil).
		Times(1)
	mockDB.EXPECT().
		DeleteUser(uint(2)).
		Return(nil).
		Times(1)

	h := NewMyHandler(mockDB)

	userToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
		Id:   1,
		Role: models.USER,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
		},
	})

	// ============================
	// TEST: Missing JWT token
	// ============================
	t.Run("Missing JWT token", func(t *testing.T) {
		payload = `{"id": 1}`
		req = httptest.NewRequest(http.MethodDelete, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		// not setting "user" in context
		if err = h.DeleteUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusBadRequest, httpErr.Code)
			a.Equal("jwt token missing or invalid", httpErr.Message)
		}
	})

	// ============================
	// TEST: Self DELETE
	// ============================
	t.Run("Self DELETE", func(t *testing.T) {
		rec = httptest.NewRecorder()

		payload = `{"id": 1}`
		req = httptest.NewRequest(http.MethodDelete, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", userToken)

		a.NoError(h.DeleteUser()(ctx))
		a.Equal(http.StatusOK, rec.Code)
	})

	// ============================
	// TEST: Admin deletes someone
	// ============================
	t.Run("Admin deletes someone", func(t *testing.T) {
		rec = httptest.NewRecorder()

		payload = `{"id": 2}`
		req = httptest.NewRequest(http.MethodDelete, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		adminToken := jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   1,
			Role: models.ADMIN,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})

		ctx := e.NewContext(req, rec)
		ctx.Set("user", adminToken)

		a.NoError(h.DeleteUser()(ctx))
		a.Equal(http.StatusOK, rec.Code)
	})

	// ============================
	// TEST: User deleting someone
	// ============================
	t.Run("User deleting someone", func(t *testing.T) {
		rec = httptest.NewRecorder()

		payload = `{"id": 2}`
		req = httptest.NewRequest(http.MethodDelete, "/users", strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", userToken)
		if err = h.DeleteUser()(ctx); a.Error(err) {
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusUnauthorized, httpErr.Code)
			a.Equal("insufficient privileges", httpErr.Message)
		}
	})

}

func TestVoteUser(t *testing.T) {
	var (
		idNotExists uint = 0
		idVoter     uint = 1
		voterToken       = jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   1,
			Role: models.USER,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
		dbErrCode    = http.StatusNotFound
		dbErrMessage = "target of the vote does not exist"
	)

	a := assert.New(t)
	e := echo.New()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)

	// as an error return, let's pretend that
	// the user getting voted for does not exist
	mockDB.EXPECT().
		VoteUser(idNotExists, gomock.Any(), idVoter).
		Return(echo.NewHTTPError(dbErrCode, "target of the vote does not exist")).
		Times(1)
	// OK
	mockDB.EXPECT().
		VoteUser(gomock.Any(), gomock.Any(), idVoter).
		Return(nil).
		Times(1)

	h := NewMyHandler(mockDB)

	// ============================
	// TEST: Voting for yourself
	// ============================
	t.Run("Voting for yourself", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := `{"vote": 1}`
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", idVoter), strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", idVoter))

		if err := h.VoteUser()(ctx); a.Error(err) {
			var httpErr *echo.HTTPError
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusForbidden, httpErr.Code)
			a.Equal("you cannot vote for yourself", httpErr.Message)
		}
	})

	// ============================
	// TEST: User does not exist
	// ============================
	t.Run("User does not exist", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := `{"vote": -1}`
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", idNotExists), strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", idNotExists))

		if err := h.VoteUser()(ctx); a.Error(err) {
			var httpErr *echo.HTTPError
			a.True(errors.As(err, &httpErr))

			a.Equal(dbErrCode, httpErr.Code)
			a.Equal(dbErrMessage, httpErr.Message)
		}
	})

	// ============================
	// TEST: Success
	// ============================
	t.Run("Success", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := `{"vote": 1}`
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", 2), strings.NewReader(payload))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", 2))

		a.NoError(h.VoteUser()(ctx))
		a.Equal(http.StatusAccepted, rec.Code)
	})

}

func TestWithdrawVote(t *testing.T) {
	var (
		idNoVote   uint = 2
		idVoter    uint = 1
		voterToken      = jwt.NewWithClaims(jwt.SigningMethodHS256, &myjwt.CustomClaims{
			Id:   1,
			Role: models.USER,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
			},
		})
		dbErrCode    = http.StatusNotFound
		dbErrMessage = "you have not voted for this user"
	)

	a := assert.New(t)
	e := echo.New()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)

	// as an error return, let's pretend that
	// there is no vote to withdraw
	mockDB.EXPECT().
		WithdrawVote(idNoVote, idVoter).
		Return(echo.NewHTTPError(dbErrCode, dbErrMessage)).
		Times(1)
	// OK
	mockDB.EXPECT().
		WithdrawVote(gomock.Any(), idVoter).
		Return(nil).
		Times(1)

	h := NewMyHandler(mockDB)

	// ==================================
	// TEST: Removing a vote for yourself
	// ==================================
	t.Run("Removing a vote for yourself", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", idVoter), nil)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", idVoter))

		if err := h.WithdrawVote()(ctx); a.Error(err) {
			var httpErr *echo.HTTPError
			a.True(errors.As(err, &httpErr))

			a.Equal(http.StatusForbidden, httpErr.Code)
			a.Equal("you cannot withdraw votes for your profile", httpErr.Message)
		}
	})

	// ============================
	// TEST: No vote to remove
	// ============================
	t.Run("No vote to remove", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", idNoVote), nil)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", idNoVote))

		if err := h.WithdrawVote()(ctx); a.Error(err) {
			var httpErr *echo.HTTPError
			a.True(errors.As(err, &httpErr))

			a.Equal(dbErrCode, httpErr.Code)
			a.Equal(dbErrMessage, httpErr.Message)
		}
	})

	// ============================
	// TEST: Success
	// ============================
	t.Run("Success", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/users/%d/vote", 2), nil)

		ctx := e.NewContext(req, rec)
		ctx.Set("user", voterToken)
		ctx.SetParamNames("id")
		ctx.SetParamValues(fmt.Sprintf("%d", 2))

		a.NoError(h.WithdrawVote()(ctx))
		a.Equal(http.StatusOK, rec.Code)
	})
}
