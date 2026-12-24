package otpverifications

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

type verifyOTPInput struct {
	Email   string `json:"email" transform:"lowercase"`
	OTPCode string `json:"otp_code"`
}

func (f *verifyOTPInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.OTPCode, rule.Required, rule.Min(4), rule.Max(8)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[verifyOTPInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil || user.OTPCode == nil || *user.OTPCode != form.OTPCode {
		return web.JSON(map[string]any{
			"message": "Invalid OTP code.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	now := date.Now(r)
	if user.OTPCodeExpireAt != nil && now.After(*user.OTPCodeExpireAt) {
		return web.JSON(map[string]any{
			"message": "OTP code has expired.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	user.IsVerified = 1
	user.EmailVerifiedAt = &now
	user.OTPCode = nil
	user.OTPCodeExpireAt = nil
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "OTP verified successfully.",
		"data": map[string]any{
			"token": token,
			"user":  user.Resource(),
		},
	})
}
