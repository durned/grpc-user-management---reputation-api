package service

import (
	"context"
	"fmt"
	"net"
	"testing"

	"3/database"
	"3/internal/logger"
	"3/internal/models"
	"3/internal/sanitize"

	"git.foxminded.ua/foxstudent107347/grpc-helper/myrpc"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func createTestDatabase(t *testing.T) (database.MyDatabase, *gomock.Controller) {
	ctrl := gomock.NewController(t)
	mockDB := database.NewMockMyDatabase(ctrl)

	firstHash, _ := sanitize.HashPassword(firstUser.Pass)

	mockDB.EXPECT().
		CreateUser(firstUser.Email, gomock.Any(), firstUser.Profile.FirstName, firstUser.Profile.LastName).
		Return(&firstUser.Profile.Id, nil).
		Times(1)
	mockDB.EXPECT().
		GetUserByEmail(firstUser.Email).
		Return(firstUser.Profile, nil)
	mockDB.EXPECT().
		GetUserById(uint64(firstUser.Profile.Id)).
		Return(firstUser.Profile, nil).
		Times(1)
	// Authenticate calls
	mockDB.EXPECT().
		HashForEmail(firstUser.Email).
		Return(firstHash, nil).
		Times(1)
	mockDB.EXPECT().
		IdRoleForEmail(firstUser.Email).
		Return(firstUser.Profile.Id, firstUser.Profile.Role, nil).
		Times(1)
	// (almost) Calls requiring authorization
	mockDB.EXPECT().
		UpdateUser(firstUser.Profile.Id, "", "Valera", "", "").
		Return(changes, nil).
		Times(1)
	mockDB.EXPECT().
		GetUsers(models.GetUsersMaxLimit, uint64(0)).
		Return([]database.GetUser{{
			Id:        firstUser.Profile.Id,
			FirstName: "Valera",
			LastName:  firstUser.Profile.LastName,
			Role:      firstUser.Profile.Role,
			Rating:    firstUser.Profile.Rating,
		}}, nil).
		Times(1)
	mockDB.EXPECT().
		DeleteUser(firstUser.Profile.Id).
		Return(nil).
		Times(1)

	return mockDB, ctrl
}

func createTestClient(db database.MyDatabase, ctrl *gomock.Controller) (myrpc.UserServiceClient, func()) {
	ctx := context.Background()
	if db == nil {
		logger.Custom.Log(ctx, logger.LevelFatal, "db is nil")
	}

	listener := bufconn.Listen(101024 * 1024)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(JWTAuthInterceptor),
	)
	myrpc.RegisterUserServiceServer(grpcServer, &UserService{DB: db})

	// run the server in a goroutine
	go func() {
		if err := grpcServer.Serve(listener); err != nil {
			logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("gRPC server failed to serve: %v", err))
		}
	}()

	conn, err := grpc.DialContext(ctx, "",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Custom.Log(ctx, logger.LevelFatal, fmt.Sprintf("error connecting to server: %v", err))
	}

	client := myrpc.NewUserServiceClient(conn)

	closer := func() {
		if err = listener.Close(); err != nil {
			logger.Custom.Error(fmt.Sprintf("error closing listener: %v", err))
		}
		grpcServer.GracefulStop()
		ctrl.Finish()
	}

	return client, closer
}

func TestUserService(t *testing.T) {
	ctx := context.Background()
	a := assert.New(t)

	db, ctrl := createTestDatabase(t)
	client, closer := createTestClient(db, ctrl)

	// ================
	// TEST: CreateUser
	// ================
	t.Run("Test: CreateUser()", func(t *testing.T) {
		if resp, err := client.CreateUser(ctx, &myrpc.CreateUserRequest{
			Email:     firstUser.Email,
			Password:  firstUser.Pass,
			FirstName: firstUser.Profile.FirstName,
			LastName:  firstUser.Profile.LastName},
		); a.NoError(err) {
			a.Equal(uint64(firstUser.Profile.Id), resp.Id)
		}
	})

	// ====================
	// TEST: GetUserByEmail
	// ====================
	t.Run("Test: GetUserByEmail()", func(t *testing.T) {
		if resp, err := client.GetUserByEmail(ctx, &myrpc.GetUserByEmailRequest{Email: firstUser.Email}); a.NoError(err) {
			a.Equal(uint64(firstUser.Profile.Id), resp.User.Id)
			a.Equal(firstUser.Profile.FirstName, resp.User.FirstName)
			a.Equal(firstUser.Profile.LastName, resp.User.LastName)
			a.Equal(int64(firstUser.Profile.Rating), resp.User.Rating)
			a.Equal(int64(firstUser.Profile.Rating), resp.User.Rating)
		}
	})

	// ====================
	// TEST: GetUserById
	// ====================
	t.Run("Test: GetUserById()", func(t *testing.T) {
		if resp, err := client.GetUserByID(ctx, &myrpc.GetUserByIDRequest{Id: uint64(firstUser.Profile.Id)}); a.NoError(err) {
			a.Equal(uint64(firstUser.Profile.Id), resp.User.Id)
			a.Equal(firstUser.Profile.FirstName, resp.User.FirstName)
			a.Equal(firstUser.Profile.LastName, resp.User.LastName)
			a.Equal(firstUser.Profile.Role, resp.User.Role)
			a.Equal(int64(firstUser.Profile.Rating), resp.User.Rating)
		}
	})

	// ====================
	// TEST: Authenticate
	// ====================
	token := "Bearer "
	t.Run("Test: Authenticate()", func(t *testing.T) {
		resp, err := client.Authenticate(ctx, &myrpc.AuthenticateRequest{
			Email:    firstUser.Email,
			Password: firstUser.Pass,
		})
		a.NoError(err)
		// token will be checked for validity
		// in the further tests
		token += resp.Token
	})
	ctxWithAuth := metadata.NewOutgoingContext(ctx, metadata.Pairs("authorization", token))

	// ===================
	// TEST: UpdateUser
	// ===================
	t.Run("Test: UpdateUser()", func(t *testing.T) {
		t.Run("Name", func(t *testing.T) {
			if resp, err := client.UpdateUser(ctxWithAuth, &myrpc.UpdateUserRequest{
				Id:        uint64(firstUser.Profile.Id),
				Password:  "",
				FirstName: "Valera",
				LastName:  "",
				Role:      "",
			}); a.NoError(err) {
				a.Equal(changes, resp.Changes)
			}
		})
	})

	// =================
	// TEST: GetUsers
	// =================
	t.Run("Test: GetUsers()", func(t *testing.T) {
		if resp, err := client.GetUsers(ctx, &myrpc.GetUsersRequest{
			Page:  0,
			Limit: 0,
		}); a.NoError(err) {
			a.Equal(1, len(resp.Users))
			user := resp.Users[0]
			a.Equal(uint64(firstUser.Profile.Id), user.Id)
			a.Equal("Valera", user.FirstName)
			a.Equal(firstUser.Profile.LastName, user.LastName)
			a.Equal(firstUser.Profile.Role, user.Role)
			a.Equal(int64(firstUser.Profile.Rating), user.Rating)
		}
	})

	// =================
	// TEST: DeleteUser
	// =================
	t.Run("Test: DeleteUser()", func(t *testing.T) {
		_, err := client.DeleteUser(ctxWithAuth, &myrpc.DeleteUserRequest{Id: uint64(firstUser.Profile.Id)})
		a.NoError(err)
	})

	closer()
}
