package adminusers

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type indexFilters struct {
	Q string `json:"q"`
}

type updateInput struct {
	IsVerified validation.Sometimes[bool] `json:"is_verified"`
}

func (f *updateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IsVerified),
	)
}

func Index(r *web.Request) *web.Response {
	var filters indexFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	all, err := model.Query[models.User]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	term := strings.ToLower(strings.TrimSpace(filters.Q))
	items := make([]models.UserResource, 0, len(all))
	for _, user := range all {
		if term == "" ||
			strings.Contains(strings.ToLower(user.Email), term) ||
			strings.Contains(strings.ToLower(user.FirstName), term) ||
			strings.Contains(strings.ToLower(user.LastName), term) ||
			strings.Contains(strings.ToLower(user.Name), term) {
			items = append(items, user.Resource())
		}
	}

	return inertia.Render("Admin/Users/Index", inertia.Props{
		"users":   items,
		"filters": filters,
	})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateInput]()
	if err != nil {
		return web.Fail(err)
	}

	if verified, ok := form.IsVerified.Get(); ok {
		if verified {
			now := date.Now(r)
			user.IsVerified = 1
			user.EmailVerifiedAt = &now
		} else {
			user.IsVerified = 0
			user.EmailVerifiedAt = nil
		}
	}

	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User updated.")

	return web.RedirectRoute("admin.users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == user.ID {
		inertia.Flash(r, "toast", "You cannot delete your own account.")

		return web.RedirectRoute("admin.users.index")
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User deleted.")

	return web.RedirectRoute("admin.users.index")
}
