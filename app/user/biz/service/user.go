package service

import (
	"context"
	"errors"
	"regexp"
	"unicode/utf8"

	"example.com/liveplatform/app/user/biz/model"
	"gorm.io/gorm"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidParam       = errors.New("invalid parameter")
	ErrUserExists         = errors.New("username already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

var usernamePattern = regexp.MustCompile(
	`^[a-z0-9_]{3,32}$`,
)

type UserRepository interface {
	Create(
		ctx context.Context,
		user *model.User,
	) error

	FindByUsername(
		ctx context.Context,
		username string,
	) (*model.User, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*model.User, error)
}

type UserService struct {
	repo      UserRepository
	dummyHash []byte
}

func NewUserService(
	repo UserRepository,
) (*UserService, error) {

	dummyHash, err := bcrypt.GenerateFromPassword(
		[]byte("dummy-password-not-an-account"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	return &UserService{
		repo:      repo,
		dummyHash: dummyHash,
	}, nil
}

func validPassword(password string) bool {
	return utf8.ValidString(password) &&
		utf8.RuneCountInString(password) >= 15 &&
		len(password) <= 72
}

func (s *UserService) Register(
	ctx context.Context,
	username string,
	password string,
) (*model.User, error) {

	// 1. 校验输入
	if !usernamePattern.MatchString(username) ||
		!validPassword(password) {
		return nil, ErrInvalidParam
	}

	// 2. 生成密码哈希
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	// 3. 构造数据库模型
	user := &model.User{
		Username:     username,
		PasswordHash: string(hash),
	}

	// 4. 写入数据库
	err = s.repo.Create(ctx, user)

	// 5. 处理唯一索引冲突
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, ErrUserExists
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(
	ctx context.Context,
	username string,
	password string,
) (*model.User, error) {

	if !usernamePattern.MatchString(username) ||
		!validPassword(password) {
		return nil, ErrInvalidCredentials
	}

	// 1. 根据用户名查询数据库
	user, err := s.repo.FindByUsername(ctx, username)

	// 2. 用户不存在，也执行一次 bcrypt
	if errors.Is(err, gorm.ErrRecordNotFound) {

		_ = bcrypt.CompareHashAndPassword(
			s.dummyHash,
			[]byte(password),
		)

		return nil, ErrInvalidCredentials
	}

	// 3. 数据库异常
	if err != nil {
		return nil, err
	}

	// 4. 验证密码
	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetByID(
	ctx context.Context,
	userID int64,
) (*model.User, error) {

	if userID <= 0 {
		return nil, ErrInvalidParam
	}

	user, err := s.repo.FindByID(ctx, userID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}

	return user, err
}
