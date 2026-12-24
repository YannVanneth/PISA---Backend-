package actions

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

const otpTTL = 15 * time.Minute

func GenerateOTP() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "1234"
	}

	return fmt.Sprintf("%04d", n.Int64()+1000)
}

func AssignOTP(ctx context.Context, user *models.User) (string, error) {
	code := GenerateOTP()
	expiresAt := date.Now(ctx).Add(otpTTL)
	user.OTPCode = &code
	user.OTPCodeExpireAt = &expiresAt

	if err := model.Save(ctx, user); err != nil {
		return "", fmt.Errorf("saving otp: %w", err)
	}

	return code, nil
}
