package serviceauth

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/models/entity"
	"github.com/Zyprush18/Scorely/models/request"
	"github.com/Zyprush18/Scorely/repository/repoauth"
	"github.com/redis/go-redis/v9"
)

const (
	loginMaxAttempts    = 5
	loginLockTTL        = 15 * time.Minute
	loginIPMaxAttempts  = 30
	registerMaxAttempts = 10
	registerLockTTL     = time.Hour
)

var ErrClassNotFound = errors.New("class not found")

type AuthService interface {
	Loginuser(ctx context.Context, data *request.Login, ip string) (string, error)
	Signup(ctx context.Context, data *request.Register, ip string) error
	Logout(ctx context.Context, userID int, tokenID string) error
}

type ServiceRepoAuth struct {
	red            *redis.Client
	jwt_secret     string
	refresh_secret string
	repo           repoauth.RepoAuth
}

func ConnectRepo(rds *redis.Client, r repoauth.RepoAuth) AuthService {
	return &ServiceRepoAuth{
		red:            rds,
		jwt_secret:     os.Getenv("JWT_SECRET_KEY"),
		refresh_secret: os.Getenv("REFRESH_SECRET_KEY"),
		repo:           r,
	}
}

func (s *ServiceRepoAuth) tooManyAttempts(ctx context.Context, key string, max int64, ttl time.Duration) (bool, error) {
	if s.red == nil {
		return false, nil
	}
	attempts, err := s.red.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if attempts == 1 {
		s.red.Expire(ctx, key, ttl)
	}
	return attempts > max, nil
}

func (s *ServiceRepoAuth) Loginuser(ctx context.Context, req *request.Login, ip string) (string, error) {
	attemptKey := "login_attempt:" + ip + ":" + req.Email
	blocked, err := s.tooManyAttempts(ctx, attemptKey, loginMaxAttempts, loginLockTTL)
	if err != nil {
		return "", err
	}
	if !blocked {
		blocked, err = s.tooManyAttempts(ctx, "login_ip:"+ip, loginIPMaxAttempts, loginLockTTL)
		if err != nil {
			return "", err
		}
	}
	if blocked {
		return "", helper.ErrTooManyAttempts
	}

	data, err := s.repo.Login(ctx, req.Email)
	if err != nil {
		return "", err
	}

	if err := helper.DecryptPassword(data.Password, req.Password); err != nil {
		return "", err
	}

	token, err := helper.GenerateToken(s.jwt_secret, data.IdUser, data.Role.CodeRole, helper.TokenTypeAccess, helper.AccessTokenTTL)
	if err != nil {
		return "", err
	}

	refreshtoken, err := helper.GenerateToken(s.refresh_secret, data.IdUser, data.Role.CodeRole, helper.TokenTypeRefresh, helper.RefreshTokenTTL)
	if err != nil {
		return "", err
	}

	if err := s.red.Set(ctx, "refresh_token:"+strconv.Itoa(int(data.IdUser)), refreshtoken, helper.RefreshTokenTTL).Err(); err != nil {
		return "", err
	}

	s.red.Del(ctx, attemptKey)

	return token, nil
}

func (s *ServiceRepoAuth) Signup(ctx context.Context, data *request.Register, ip string) error {
	blocked, err := s.tooManyAttempts(ctx, "register_ip:"+ip, registerMaxAttempts, registerLockTTL)
	if err != nil {
		return err
	}
	if blocked {
		return helper.ErrTooManyAttempts
	}

	ok, err := s.repo.ClassExists(ctx, data.ClassId)
	if err != nil {
		return err
	}
	if !ok {
		return ErrClassNotFound
	}

	role, err := s.repo.FindRoleByCode(ctx, "student")
	if err != nil {
		return err
	}

	hash, err := helper.HashingPassword(data.Password)
	if err != nil {
		return err
	}

	phone, err := strconv.ParseUint(data.Phone, 10, 64)
	if err != nil {
		return errors.New("invalid phone")
	}

	user := &entity.Users{
		Email:    data.Email,
		Password: hash,
		RoleId:   role.IdRole,
		Model:    helper.Models{CreatedAt: time.Now().Local()},
	}
	student := &entity.Students{
		Name:    data.Name,
		Nisn:    data.Nisn,
		Gender:  data.Gender,
		Address: data.Address,
		Phone:   uint(phone),
		ClassId: data.ClassId,
		Model:   helper.Models{CreatedAt: time.Now().Local()},
	}

	return s.repo.RegisterStudent(ctx, user, student)
}

func (s *ServiceRepoAuth) Logout(ctx context.Context, userID int, tokenID string) error {
	if err := s.red.Del(ctx, "refresh_token:"+strconv.Itoa(userID)).Err(); err != nil {
		return err
	}

	if err := s.red.Set(ctx, "blacklist_token:"+tokenID, true, helper.AccessTokenTTL).Err(); err != nil {
		return err
	}

	return nil
}