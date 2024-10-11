package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"3.1/database"
	_ "3.1/internal/sanitize" // for init() to run

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// Most methods require auth, so no additional
// checks are done for existence in the database.
// Most return statements are also connected to
// backend fails, or some context data not being set,
// which is in turn contradicted by using auth with an
// explicit ctx.Set() statement.

func TestMyHandler_MyBasicAuth(t *testing.T) {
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
				if assert.True(t, ok) {
					assert.Equal(t, tt.wantErrCode, httpErr.Code)
					assert.Equal(t, tt.wantErrMsg, httpErr.Message)
				}
			}

			assert.Equalf(t, tt.want, got, "MyBasicAuth(%v, %v, %v)", tt.args.login, tt.args.password, tt.args.c)
			if tt.wantData {
				assert.Equal(t, "valid@gmail.com", c.Get("email").(string))
			}
		})
	}
}

func TestCreateUser(t *testing.T) {
	e := echo.New()
	rec := httptest.NewRecorder()

	emailNew := "test@test.com"
	emailSame := "duplicate@test.com"

	fName := "Alan"
	lName := "Turing"
	pass := "TestPa55word!"

	var id uint = 1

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
	if assert.NoError(t, h.CreateUser()(ctx)) {
		assert.Equal(t, http.StatusCreated, rec.Code)

		// parse the JSON response
		var response map[string]interface{}
		err := json.Unmarshal(rec.Body.Bytes(), &response)
		if assert.NoError(t, err) {
			// verify the id
			assert.Equal(t, float64(id), response["id"]) // Note: JSON numbers are parsed as float64
		}
	}

	// Reset
	rec = httptest.NewRecorder()

	payload = fmt.Sprintf(`{"email": "%s", "password": "%s", "first_name": "%s", "last_name": "%s"}`, emailSame, pass, fName, lName)
	req = httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	ctx = e.NewContext(req, rec)

	err := h.CreateUser()(ctx)
	if assert.Error(t, err) {
		// check that the error is of type *echo.HTTPError
		var httpErr *echo.HTTPError
		ok := errors.As(err, &httpErr)
		assert.True(t, ok)
		assert.Equal(t, http.StatusConflict, httpErr.Code)
		assert.Equal(t, fmt.Sprintf("user %s already exists: id=%d", emailSame, id), httpErr.Message)
	}
}

func TestGetUsers(t *testing.T) {
	// Query params are very trivial, yet bulletproof.
	// For how a test case would look, see lines 363:377
	e := echo.New()
	rec := httptest.NewRecorder()

	sliceTen := []database.GetUser{}
	for i := 0; i < 10; i++ {
		sliceTen = append(sliceTen, database.GetUser{})
	}

	totalSix := []database.GetUser{}
	for i := 0; i < 3; i++ {
		totalSix = append(totalSix, database.GetUser{})
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// Defaults
	mockDB.EXPECT().
		GetUsers(10, 0).
		Return(sliceTen, nil).
		Times(1)
	// Set
	mockDB.EXPECT().
		GetUsers(3, 3).
		Return(totalSix, nil).
		Times(1)

	h := NewMyHandler(mockDB)

	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	ctx := e.NewContext(req, rec)

	if assert.NoError(t, h.GetUsers()(ctx)) {
		assert.Equal(t, http.StatusOK, rec.Code)

		var profiles []database.GetUser
		err := json.Unmarshal(rec.Body.Bytes(), &profiles)
		if assert.NoError(t, err) {
			// that's basically it
			assert.Len(t, profiles, 10)
		}
	}

	// reset
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/profile?page=2&limit=3", nil)
	ctx = e.NewContext(req, rec)
	ctx.SetParamNames("page")
	ctx.SetParamValues("2")
	ctx.SetParamNames("limit")
	ctx.SetParamValues("3")

	if assert.NoError(t, h.GetUsers()(ctx)) {
		assert.Equal(t, http.StatusOK, rec.Code)

		var profiles []database.GetUser
		err := json.Unmarshal(rec.Body.Bytes(), &profiles)
		if assert.NoError(t, err) {
			// that's basically it
			assert.Len(t, profiles, 3)
		}
	}
}

func TestGetUserById(t *testing.T) {
	var unknown uint64 = 37
	var known uint64 = 63

	e := echo.New()
	rec := httptest.NewRecorder()

	someProfile := database.GetUser{uint(known), "Lee", "Oswald"}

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

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/profile/%d", unknown), nil)
	ctx := e.NewContext(req, rec)
	ctx.SetParamNames("id")
	ctx.SetParamValues(fmt.Sprintf("%d", unknown))

	err := h.GetUserById()(ctx)
	if assert.Error(t, err) {
		var httpErr *echo.HTTPError
		ok := errors.As(err, &httpErr)
		assert.True(t, ok)
		assert.Equal(t, http.StatusNotFound, httpErr.Code)
	}

	// reset
	rec = httptest.NewRecorder()

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/profile/%d", known), nil)
	ctx = e.NewContext(req, rec)
	ctx.SetParamNames("id")
	ctx.SetParamValues(fmt.Sprintf("%d", known))

	if assert.NoError(t, h.GetUserById()(ctx)) {
		assert.Equal(t, http.StatusOK, rec.Code)

		var profile database.GetUser
		err = json.Unmarshal(rec.Body.Bytes(), &profile)
		if assert.NoError(t, err) {
			assert.Equal(t, profile, someProfile)
		}
	}
}

// This handler either fails or succeeds, and on success it
// reports the changes made. Those changes are constructed
// in the db method, and there are quite some possibilities
// for what it can look like. Here, this range will not be
// tested, nor will invalid input values be tested.
// It is not its main goal, since that is handled by
// different packages and methods respectively.
func TestUpdateUser(t *testing.T) {
	e := echo.New()
	rec := httptest.NewRecorder()

	// As an example, I will mock changing
	// a password and last name.
	email := "johndoe@google.net"
	newPass := "Good-LookingNewPa55word!"
	newLastName := "Bush"

	res := "updated user 19: password; last_name: Harrington --> Bush"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	mockDB.EXPECT().
		UpdateUser(email, gomock.Any(), "", newLastName).
		Return(res, nil).
		Times(1)

	h := NewMyHandler(mockDB)

	payload := fmt.Sprintf(`{"password": "%s", "first_name": "", "last_name": "%s"}`, newPass, newLastName)
	req := httptest.NewRequest(http.MethodPatch, "/account", strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	ctx := e.NewContext(req, rec)
	ctx.Set("email", email)

	if err := h.UpdateUser()(ctx); assert.NoError(t, err) {
		assert.Equal(t, http.StatusOK, rec.Code)

		// parse the JSON response
		var response map[string]interface{}
		err = json.Unmarshal(rec.Body.Bytes(), &response)
		if assert.NoError(t, err) {
			// verify the response message
			assert.Equal(t, res, response["message"])
		}
	}
}

func TestDeleteUser(t *testing.T) {
	e := echo.New()
	rec := httptest.NewRecorder()

	email := "delete@account.me"

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockDB := database.NewMockMyDatabase(ctrl)
	// Success
	mockDB.EXPECT().
		DeleteUser(email).
		Return(nil).
		Times(1)

	h := NewMyHandler(mockDB)

	req := httptest.NewRequest(http.MethodDelete, "/account", nil)
	ctx := e.NewContext(req, rec)
	ctx.Set("email", email)

	if assert.NoError(t, h.DeleteUser()(ctx)) {
		assert.Equal(t, http.StatusOK, rec.Code)
	}
}
