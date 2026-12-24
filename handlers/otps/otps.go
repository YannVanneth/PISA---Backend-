package otps

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type sendOTPInput struct {
	Email   string `json:"email" transform:"lowercase"`
	Purpose string `json:"purpose"`
}

func (f *sendOTPInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Purpose, rule.In("register", "password_reset")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[sendOTPInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return web.JSON(map[string]any{
			"message": "User not found.",
		}).WithStatus(http.StatusNotFound)
	}

	if _, err := actions.AssignOTP(r, &user); err != nil {
		return web.Fail(err)
	}

	message := "Verification OTP sent."
	if form.Purpose == "password_reset" {
		message = "Password reset OTP sent."
	}

	return web.JSON(map[string]any{
		"message": message,
	})
}
