package service

import (
	"context"
	"fmt"

	db "3/database"
	"3/internal/jwt"
	"3/internal/logger"
	"3/internal/models"
	"3/internal/sanitize"

	"git.foxminded.ua/foxstudent107347/grpc-helper/myrpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type UserService struct {
	myrpc.UnimplementedUserServiceServer
	DB db.MyDatabase
}

func (s *UserService) mustEmbedUnimplementedUserServiceServer() {}

func (s *UserService) Authenticate(_ context.Context, req *myrpc.AuthenticateRequest) (*myrpc.AuthenticateResponse, error) {
	// similar to basic auth
	if !(len(req.Email) > 0) {
		return nil, status.Error(codes.InvalidArgument, "email field is empty")
	} else if !(len(req.Password) > 0) {
		return nil, status.Error(codes.InvalidArgument, "password field is empty")
	}

	passwordHash, err := s.DB.HashForEmail(req.Email)
	if err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	match := sanitize.CheckPasswordHash(req.Password, passwordHash)
	if !match {
		return nil, status.Error(codes.InvalidArgument, "invalid password")
	}

	// actual jwt logic
	id, role, err := s.DB.IdRoleForEmail(req.Email)
	if err != nil {
		return nil, models.ErrGRPCBackend
	}

	var token string
	if token, err = jwt.GenerateJWT(id, role); err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	logger.Custom.Info(fmt.Sprintf("generated a token for user %d", id))

	return &myrpc.AuthenticateResponse{Token: token}, nil
}

func (s *UserService) CreateUser(_ context.Context, req *myrpc.CreateUserRequest) (*myrpc.CreateUserResponse, error) {
	if err := sanitize.ValidateRegisterReq(&models.RegisterReq{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}); err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	var err error
	if req.Password, err = sanitize.HashPassword(req.Password); err != nil {
		return nil, models.ErrGRPCBackend
	}

	var id *uint
	if id, err = s.DB.CreateUser(req.Email, req.Password, req.FirstName, req.LastName); err != nil {
		return nil, err
	}

	logger.Custom.Info(fmt.Sprintf("user created: email=%s, id=%d", req.Email, *id))
	return &myrpc.CreateUserResponse{Id: uint64(*id)}, nil
}

func (s *UserService) GetUserByEmail(_ context.Context, req *myrpc.GetUserByEmailRequest) (*myrpc.GetUserByEmailResponse, error) {
	user, err := s.DB.GetUserByEmail(req.Email)
	if err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	return &myrpc.GetUserByEmailResponse{User: &myrpc.User{
		Id:        uint64(user.Id),
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		Rating:    int64(user.Rating),
	}}, nil
}

func (s *UserService) GetUserByID(_ context.Context, req *myrpc.GetUserByIDRequest) (*myrpc.GetUserByIDResponse, error) {
	if !(req.Id > 0) {
		return nil, status.Error(codes.InvalidArgument, "id must be > 0")
	}

	res, err := s.DB.GetUserById(req.Id)
	if err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	return &myrpc.GetUserByIDResponse{User: &myrpc.User{
		Id:        uint64(res.Id),
		FirstName: res.FirstName,
		LastName:  res.LastName,
		Role:      res.Role,
		Rating:    int64(res.Rating),
	}}, nil
}

func (s *UserService) GetUsers(_ context.Context, req *myrpc.GetUsersRequest) (*myrpc.GetUsersResponse, error) {
	if req.Limit > models.GetUsersMaxLimit {
		return nil, status.Errorf(codes.InvalidArgument, "limit must be [1;%d]", models.GetUsersMaxLimit)
	}

	if req.Limit == 0 {
		req.Limit = models.GetUsersMaxLimit
	}

	if req.Page == 0 {
		req.Page = 1
	}

	offset := (req.Page - 1) * req.Limit
	res, err := s.DB.GetUsers(req.Limit, offset)
	if err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	users := make([]*myrpc.User, len(res))
	for i := range res {
		users[i] = &myrpc.User{
			Id:        uint64(res[i].Id),
			FirstName: res[i].FirstName,
			LastName:  res[i].LastName,
			Role:      res[i].Role,
			Rating:    int64(res[i].Rating),
		}
	}

	return &myrpc.GetUsersResponse{Users: users}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, req *myrpc.UpdateUserRequest) (*myrpc.UpdateUserResponse, error) {
	var err error

	if err = sanitize.ValidateUpdateReq(&models.UpdateReq{
		Id:        uint(req.Id),
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      req.Role,
	}); err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	var res string
	actorId, actorRole := ctx.Value("id").(uint64), ctx.Value("role").(string)

	if req.Id == actorId {
		if len(req.Password) > 0 {
			req.Password, err = sanitize.HashPassword(req.Password)
		}

		if len(req.Role) > 0 {
			switch actorRole {
			case models.USER:
				if req.Role != models.USER {
					return nil, models.ErrGRPCBackend
				}
				req.Role = "" // to avoid vacuous db changes
			case models.MODER:
				if req.Role == models.ADMIN {
					return nil, models.ErrGRPCBackend
				} else if req.Role == models.MODER {
					req.Role = "" // to avoid vacuous db changes
				}
			}
		}

		res, err = s.DB.UpdateUser(uint(req.Id), req.Password, req.FirstName, req.LastName, req.Role)
		if err != nil {
			return nil, models.HTTPErrToGRPCErr(err)
		}

		logger.Custom.Info(fmt.Sprintf("updated user %d", req.Id))
		return &myrpc.UpdateUserResponse{Changes: res}, nil
	}

	switch actorRole {
	case models.ADMIN:
		if len(req.Password) > 0 {
			return nil, models.ErrGRPCUnauthorized
		}
	default:
		return nil, models.ErrGRPCUnauthorized
	}

	if req.Password == "" && req.FirstName == "" && req.LastName == "" && req.Role == "" {
		return &myrpc.UpdateUserResponse{Changes: ""}, nil
	}

	res, err = s.DB.UpdateUser(uint(req.Id), req.Password, req.FirstName, req.LastName, req.Role)
	if err != nil {
		return nil, models.HTTPErrToGRPCErr(err)
	}

	logger.Custom.Info(fmt.Sprintf("updated user %d", req.Id))

	return &myrpc.UpdateUserResponse{Changes: res}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, req *myrpc.DeleteUserRequest) (*emptypb.Empty, error) {
	if err := sanitize.Validate.Struct(models.DeleteReq{Id: uint(req.Id)}); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	actorId, actorRole := ctx.Value("id").(uint64), ctx.Value("role").(string)

	if actorId == req.Id {
		if err := s.DB.DeleteUser(uint(req.Id)); err != nil {
			return nil, models.HTTPErrToGRPCErr(err)
		}
		return &emptypb.Empty{}, nil
	}

	switch actorRole {
	case models.ADMIN:
		if err := s.DB.DeleteUser(uint(req.Id)); err != nil {
			return nil, models.HTTPErrToGRPCErr(err)
		}
		return &emptypb.Empty{}, nil
	}

	return nil, models.ErrGRPCUnauthorized
}
