package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/categories"
	"app/handlers/commentreactions"
	"app/handlers/comments"
	"app/handlers/favorites"
	"app/handlers/ingredients"
	"app/handlers/notificationreads"
	"app/handlers/notifications"
	"app/handlers/oauthcallbacks"
	"app/handlers/otps"
	"app/handlers/otpverifications"
	"app/handlers/profile"
	"app/handlers/reciperatings"
	"app/handlers/recipes"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version).Name("api.version")

	v1 := route.Prefix("/v1").Name("v1.")

	// Public authentication
	authGroup := v1.Prefix("/auth").Name("auth.")
	authGroup.Post("/login", sessions.Store).Name("login")
	authGroup.Post("/register", registrations.Store).Name("register")
	authGroup.Delete("/registration", registrations.Destroy).Name("registration.destroy")
	authGroup.Post("/otp/send", otps.Store).Name("otp.send")
	authGroup.Post("/otp/verify", otpverifications.Store).Name("otp.verify")
	authGroup.Post("/oauth/{provider}", oauthcallbacks.Store).
		Where("provider", routing.In("google", "facebook")).
		Name("oauth.callback")

	// Public catalog & discovery
	v1.Resource("recipes", routing.Resource{
		Index: recipes.Index,
		Show:  recipes.Show,
	})
	v1.Get("/categories", categories.Index).Name("categories.index")
	v1.Get("/ingredients", ingredients.Index).Name("ingredients.index")

	// Optional-auth endpoints (enrich response with user-specific state when Bearer token is present)
	optionalAuth := v1.Middleware(auth.Via(apitokens.User).Optional())
	optionalAuth.Get("/recipes/{recipe}/comments", comments.Index).
		Where("recipe", routing.Number).
		Name("recipes.comments.index")
	optionalAuth.Get("/recipes/{recipe}/rating", reciperatings.Show).
		Where("recipe", routing.Number).
		Name("recipes.rating.show")

	// Protected endpoints (Bearer token required)
	v1.Middleware(auth.Via(apitokens.User)).Group(func(authed *routing.Router) {
		authed.Delete("/auth/logout", sessions.Destroy).Name("auth.logout")

		authed.Singleton("profile", routing.Singleton{
			Show:   profile.Show,
			Update: profile.Update,
		})

		authed.Post("/recipes/{recipe}/comments", comments.Store).
			Where("recipe", routing.Number).
			Name("recipes.comments.store")
		authed.Put("/comments/{comment}/reaction", commentreactions.Update).
			Where("comment", routing.Number).
			Name("comments.reaction.update")

		authed.Put("/recipes/{recipe}/rating", reciperatings.Update).
			Where("recipe", routing.Number).
			Name("recipes.rating.update")

		authed.Get("/favorites", favorites.Index).Name("favorites.index")
		authed.Post("/favorites", favorites.Store).Name("favorites.store")
		authed.Delete("/favorites/{recipe}", favorites.Destroy).
			Where("recipe", routing.Number).
			Name("favorites.destroy")

		authed.Get("/notifications", notifications.Index).Name("notifications.index")
		authed.Post("/notifications/reads", notificationreads.Store).Name("notifications.reads.store")
		authed.Patch("/notifications/{notification}", notifications.Update).
			Where("notification", routing.Number).
			Name("notifications.update")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
