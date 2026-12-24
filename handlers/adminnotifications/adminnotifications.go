package adminnotifications

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeInput struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Type    string `json:"type"`
	UserID  *int64 `json:"user_id"`
}

func (f *storeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Message, rule.Required, rule.Max(1000)),
		rule.Field(&f.Type, rule.Required, rule.In("announcement", "general", "reply", "like")),
	)
}

type notificationItem struct {
	models.NotificationResource
	UserEmail string `json:"user_email"`
}

func Index(r *web.Request) *web.Response {
	notifications, err := model.Query[models.Notification]().
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	emails := make(map[int64]string, len(users))
	userResources := make([]models.UserResource, 0, len(users))
	for _, u := range users {
		emails[u.ID] = u.Email
		userResources = append(userResources, u.Resource())
	}

	items := make([]notificationItem, 0, len(notifications))
	for _, n := range notifications {
		items = append(items, notificationItem{
			NotificationResource: n.Resource(),
			UserEmail:            emails[n.UserID],
		})
	}

	return inertia.Render("Admin/Notifications/Index", inertia.Props{
		"notifications": items,
		"users":         userResources,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeInput]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	dateStr := now.Format("2006-01-02")
	timeStr := now.Format("15:04")

	var recipientIDs []int64
	if form.UserID != nil && *form.UserID > 0 {
		recipientIDs = []int64{*form.UserID}
	} else {
		users, err := model.Query[models.User]().Get(r)
		if err != nil {
			return web.Fail(err)
		}
		recipientIDs = make([]int64, 0, len(users))
		for _, u := range users {
			recipientIDs = append(recipientIDs, u.ID)
		}
	}

	for _, uid := range recipientIDs {
		notif := models.Notification{
			UserID:  uid,
			Title:   form.Title,
			Message: form.Message,
			Date:    dateStr,
			Time:    timeStr,
			Type:    form.Type,
		}
		if err := model.Create(r, &notif); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Notification sent.")

	return web.RedirectRoute("admin.notifications.index")
}

func Destroy(r *web.Request) *web.Response {
	notif, err := model.FromRoute[models.Notification](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &notif); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Notification deleted.")

	return web.RedirectRoute("admin.notifications.index")
}
