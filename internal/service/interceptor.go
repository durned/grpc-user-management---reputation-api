package service

import (
	"context"
	"strings"

	myjwt "3/internal/jwt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var protectedMethods = map[string]struct{}{
	"/myrpc.UserService/UpdateUser": {},
	"/myrpc.UserService/DeleteUser": {},
}

func JWTAuthInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	if _, ok := protectedMethods[info.FullMethod]; ok {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		authSlice := md["authorization"]
		if len(authSlice) == 0 || !strings.HasPrefix(authSlice[0], "Bearer ") {
			return nil, status.Error(codes.InvalidArgument, "missing or invalid authorization type (must be bearer with jwt)")
		}
		tokenString := strings.TrimPrefix(authSlice[0], "Bearer ")

		claims, err := myjwt.JWTgRPCParser(tokenString)
		if err != nil {
			return nil, err
		}

		ctx = context.WithValue(ctx, "id", uint64(claims.Id))
		ctx = context.WithValue(ctx, "role", claims.Role)
	}

	return handler(ctx, req)
}
