package registrations

import (
	"net/http"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apitokens"
	"app/models"
)

type storeInput struct {
	Email     string      `json:"email" transform:"lowercase"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Password  string      `json:"password"`
	Avatar    *web.Upload `json:"avatar"`
}

func (f *storeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.FirstName, rule.Required, rule.Max(100)),
		rule.Field(&f.LastName, rule.Required, rule.Max(100)),
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
		rule.Field(&f.Avatar, rule.Image, rule.Max(5120)),
	)
}

type destroyInput struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *destroyInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeInput]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := model.Query[models.User]().WhereEq("email", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.JSON(map[string]any{
			"message": "Email is already registered.",
		}).WithStatus(http.StatusConflict)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	var imageURL *string
	if form.Avatar != nil {
		disk := storage.Use("public")
		path, err := form.Avatar.Store(r, disk, "avatars")
		if err != nil {
			return web.Fail(err)
		}
		url := "/storage/" + path
		imageURL = &url
	}

	user := models.User{
		Name:      strings.TrimSpace(form.FirstName + " " + form.LastName),
		FirstName: form.FirstName,
		LastName:  form.LastName,
		Email:     form.Email,
		Password:  hashed,
		ImageURL:  imageURL,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.AssignOTP(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"message": "Registration successful. Please verify your OTP.",
		"data": map[string]any{
			"token": token,
			"user":  user.Resource(),
		},
	})
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[destroyInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().
		WhereEq("email", form.Email).
		WhereEq("is_verified", 0).
		First(r)
	if err != nil {
		return web.JSON(map[string]any{
			"message": "No pending registration found.",
			"data":    map[string]any{"canceled": false},
		})
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Registration canceled.",
		"data":    map[string]any{"canceled": true},
	})
}
