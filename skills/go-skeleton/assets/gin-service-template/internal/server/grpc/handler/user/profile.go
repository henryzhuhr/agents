package user

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"example.com/gin-layout/internal/model"
	userservice "example.com/gin-layout/internal/service/user"
	userv1 "example.com/gin-layout/pkg/grpc/user/v1"
)

// Server 将用户资料用例适配为 RPC，数据来源和错误摘要策略由进程注入。
type Server struct {
	userv1.UnimplementedUserServiceServer
	Users        userservice.Reader
	Logger       *slog.Logger
	ErrorSummary func(error) string // 可选。未提供时只记录通用错误类别。
}

// GetProfile implements [userv1.UserServiceServer.GetProfile].
func (s *Server) GetProfile(ctx context.Context, req *userv1.GetProfileRequest) (*userv1.GetProfileResponse, error) {
	user, err := userservice.NewProfileService(ctx, s.Users).Get(req.GetId())
	if err != nil {
		switch {
		case errors.Is(err, userservice.ErrInvalidID):
			return nil, status.Error(codes.InvalidArgument, "invalid user ID")
		case errors.Is(err, model.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, "request canceled")
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, "deadline exceeded")
		default:
			summary := "internal error"
			if s.ErrorSummary != nil {
				summary = s.ErrorSummary(err)
			}
			s.Logger.ErrorContext(ctx, "load user profile", "method", userv1.UserService_GetProfile_FullMethodName, "code", codes.Internal.String(), "error", summary)
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}
	return &userv1.GetProfileResponse{Id: user.ID, Name: user.Name}, nil
}
