package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              int64      `json:"user_profile_id"`
	Name            string     `json:"name"`
	FirstName       string     `json:"first_name" db:",default"`
	LastName        string     `json:"last_name" db:",default"`
	Email           string     `json:"email"`
	PhoneNumber     *string    `json:"phone_number"`
	ImageURL        *string    `json:"image_url"`
	IsVerified      int64      `json:"is_verified" db:",default"`
	OTPCode         *string    `json:"-"`
	OTPCodeExpireAt *time.Time `json:"-"`
	APIToken        *string    `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func (u User) ProfilePayload() map[string]any {
	return map[string]any{
		"user_id":         u.ID,
		"user_profile_id": u.ID,
		"first_name":      u.FirstName,
		"last_name":       u.LastName,
		"email":           u.Email,
		"phone_number":    u.PhoneNumber,
		"image_url":       u.ImageURL,
		"is_verified":     u.IsVerified,
		"created_at":      u.CreatedAt,
		"updated_at":      u.UpdatedAt,
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
