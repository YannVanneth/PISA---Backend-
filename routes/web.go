package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admincategories"
	"app/handlers/admincomments"
	"app/handlers/admindashboard"
	"app/handlers/adminnotifications"
	"app/handlers/adminrecipes"
	"app/handlers/adminsessions"
	"app/handlers/adminusers"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(guest *routing.Router) {
		guest.Get("/login", adminsessions.Create).Name("login")
		guest.Post("/login", adminsessions.Store).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}).Post("/logout", adminsessions.Destroy).Name("logout")

	route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(admin *routing.Router) {
		admin.Get("/", admindashboard.Show).Name("dashboard")

		adminNamed := admin.Name("admin.")
		adminNamed.Resource("recipes", routing.Resource{
			Index:   adminrecipes.Index,
			Create:  adminrecipes.Create,
			Store:   adminrecipes.Store,
			Edit:    adminrecipes.Edit,
			Update:  adminrecipes.Update,
			Destroy: adminrecipes.Destroy,
		})

		adminNamed.Resource("categories", routing.Resource{
			Index:   admincategories.Index,
			Store:   admincategories.Store,
			Update:  admincategories.Update,
			Destroy: admincategories.Destroy,
		})

		adminNamed.Resource("users", routing.Resource{
			Index:   adminusers.Index,
			Update:  adminusers.Update,
			Destroy: adminusers.Destroy,
		})

		adminNamed.Resource("comments", routing.Resource{
			Index:   admincomments.Index,
			Destroy: admincomments.Destroy,
		})

		adminNamed.Resource("notifications", routing.Resource{
			Index:   adminnotifications.Index,
			Store:   adminnotifications.Store,
			Destroy: adminnotifications.Destroy,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
