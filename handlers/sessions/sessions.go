package sessions

import (
	"net/http"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

type loginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *loginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[loginInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().
		WhereEq("email", form.Email).
		First(r)
	if err != nil || !hash.Check(form.Password, user.Password) {
		return web.JSON(map[string]any{
			"message": "Invalid email or password.",
		}).WithStatus(http.StatusUnauthorized)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Login successful.",
		"data": map[string]any{
			"token": token,
			"user":  user.Resource(),
		},
	})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := apitokens.Revoke(r, user); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
