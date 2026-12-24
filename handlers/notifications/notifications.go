package notifications

import (
	"net/http"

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

	out := make([]models.NotificationResource, 0, len(items))
	for _, item := range items {
		out = append(out, item.Resource())
	}

	return web.JSON(map[string]any{
		"data": out,
	})
}

func Update(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.Notification](r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if notification.UserID != user.ID {
		return web.Abort(http.StatusNotFound)
	}

	notification.IsRead = 1
	if err := model.Save(r, &notification); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data": notification.Resource(),
	})
}
