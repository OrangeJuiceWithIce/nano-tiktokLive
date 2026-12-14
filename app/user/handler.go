package main

import (
	"context"
	"errors"
	"log"
	"strconv"

	"example.com/liveplatform/app/user/biz/service"
	"example.com/liveplatform/kitex_gen/user"
	"example.com/liveplatform/pkg/errno"
	"github.com/bytedance/gopkg/cloud/metainfo"
	"github.com/cloudwego/kitex/pkg/kerrors"
)

// UserServiceImpl implements the last service interface defined in the IDL.
type UserServiceImpl struct {
	svc *service.UserService
}

// Register implements the UserServiceImpl interface.
func (s *UserServiceImpl) Register(ctx context.Context, req *user.RegisterRequest) (resp *user.RegisterResponse, err error) {
	u, err := s.svc.Register(
		ctx,
		req.GetUsername(),
		req.GetPassword(),
	)

	if err != nil {
		return nil, toRPCError(err)
	}

	return &user.RegisterResponse{
		UserId: u.ID,
	}, nil
}

// Login implements the UserServiceImpl interface.
func (s *UserServiceImpl) Login(ctx context.Context, req *user.LoginRequest) (resp *user.LoginResponse, err error) {
	u, err := s.svc.Login(
		ctx,
		req.GetUsername(),
		req.GetPassword(),
	)

	if err != nil {
		return nil, toRPCError(err)
	}

	return &user.LoginResponse{
		UserId:   u.ID,
		Username: u.Username,
	}, nil
}

// GetMe implements the UserServiceImpl interface.
func (s *UserServiceImpl) GetMe(ctx context.Context, req *user.GetMeRequest) (resp *user.GetMeResponse, err error) {
	rawID, ok := metainfo.GetValue(
		ctx,
		"USER_ID",
	)

	uid, err := strconv.ParseInt(rawID, 10, 64)

	if !ok || err != nil || uid <= 0 {
		return nil, kerrors.NewBizStatusError(
			errno.Unauthorized,
			"unauthorized",
		)
	}

	u, err := s.svc.GetByID(ctx, uid)
	if err != nil {
		return nil, toRPCError(err)
	}

	return &user.GetMeResponse{
		UserId:   u.ID,
		Username: u.Username,
	}, nil
}

func toRPCError(err error) error {

	switch {

	case errors.Is(err, service.ErrInvalidParam):
		return kerrors.NewBizStatusError(
			errno.InvalidParam,
			"invalid parameter",
		)

	case errors.Is(err, service.ErrUserExists):
		return kerrors.NewBizStatusError(
			errno.UserAlreadyExists,
			"username already exists",
		)

	case errors.Is(err, service.ErrInvalidCredentials):
		return kerrors.NewBizStatusError(
			errno.InvalidCredentials,
			"invalid credentials",
		)

	case errors.Is(err, service.ErrUserNotFound):
		return kerrors.NewBizStatusError(
			errno.UserNotFound,
			"user not found",
		)

	default:
		log.Printf("user service internal error: %v", err)

		return errors.New("internal server error")
	}
}
