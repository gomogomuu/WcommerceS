package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"wcommerce/common"
)

func EnsureAdmin(ctx context.Context, username string, password string) (created bool, err error) {
	username = common.NormalizeUsername(username)

	if message := common.ValidateCredentials(username, password); message != "" {
		return false, errors.New("seed admin account is invalid: " + message)
	}

	_, found, err := common.ReadUserByUsername(ctx, username)
	if err != nil {
		return false, err
	}

	if found {
		return false, nil
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, err
	}

	admin := common.User{
		ID:           uuid.NewString(),
		Username:     username,
		PasswordHash: string(passwordHash),
		Role:         common.RoleAdmin,
		CreatedAt:    time.Now().UTC(),
	}

	if err := common.CreateUser(ctx, admin); err != nil {
		return false, err
	}

	return true, nil
}
