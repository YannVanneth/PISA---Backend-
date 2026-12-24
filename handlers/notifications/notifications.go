package notifications

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	items, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": items})
}
