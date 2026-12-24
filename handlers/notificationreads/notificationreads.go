package notificationreads

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		WhereEq("is_read", 0).
		Update(r, db.Values{"is_read": 1}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
