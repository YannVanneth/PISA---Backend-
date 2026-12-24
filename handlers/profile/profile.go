package profile

import (
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateProfileInput struct {
	FirstName validation.Sometimes[string]  `json:"first_name"`
	LastName  validation.Sometimes[string]  `json:"last_name"`
	Password  validation.Sometimes[string]  `json:"password"`
	ImageURL  validation.Sometimes[*string] `json:"image_url"`
	Avatar    *web.Upload                   `json:"avatar"`
}

func (f *updateProfileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(100)),
		rule.Field(&f.LastName, rule.Required, rule.Max(100)),
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
		rule.Field(&f.ImageURL, rule.Max(500)),
		rule.Field(&f.Avatar, rule.Image, rule.Max(5120)),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return web.JSON(map[string]any{
		"data": user.Resource(),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[updateProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if firstName, ok := form.FirstName.Get(); ok {
		user.FirstName = firstName
	}
	if lastName, ok := form.LastName.Get(); ok {
		user.LastName = lastName
	}
	user.Name = strings.TrimSpace(user.FirstName + " " + user.LastName)

	if imageURL, ok := form.ImageURL.Get(); ok {
		user.ImageURL = imageURL
	}
	if form.Avatar != nil {
		disk := storage.Use("public")
		path, err := form.Avatar.Store(r, disk, "avatars")
		if err != nil {
			return web.Fail(err)
		}
		url := "/storage/" + path
		user.ImageURL = &url
	}

	if password, ok := form.Password.Get(); ok {
		hashed, err := hash.Make(r, password)
		if err != nil {
			return web.Fail(err)
		}
		user.Password = hashed
	}

	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Profile updated.",
		"data":    user.Resource(),
	})
}
