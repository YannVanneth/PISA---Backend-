package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/authapi"
	"app/handlers/comments"
	"app/handlers/favorites"
	"app/handlers/notifications"
	"app/handlers/ratings"
	"app/handlers/recipes"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// Public authentication routes
	route.Post("/auth/login", authapi.Login)
	route.Post("/auth/register", authapi.Register)
	route.Get("/auth/RegisterVerifyOTP", authapi.SendRegisterOTP)
	route.Get("/auth/forgotPassword", authapi.ForgotPassword)
	route.Get("/auth/verifyOTP", authapi.VerifyOTP)
	route.Post("/auth/verifyOTP", authapi.VerifyOTP)
	route.Post("/auth/cancelRegistration", authapi.CancelRegistration)
	route.Post("/auth/google/callback", authapi.GoogleCallback)
	route.Post("/auth/facebook/callback", authapi.FacebookCallback)

	// Public recipe discovery & search routes
	route.Get("/v1/recipes", recipes.Index)
	route.Get("/v1/recipeCategories", recipes.Categories)
	route.Get("/v1/ingredients", recipes.Ingredients)
	route.Get("/v1/search", recipes.SearchAll)
	route.Get("/v1/search/recipes", recipes.SearchByName)
	route.Get("/v1/search/categoryies", recipes.SearchByCategory)
	route.Get("/v1/search/categories", recipes.SearchByCategory)
	route.Get("/v1/search/ingredients", recipes.SearchByIngredients)
	route.Get("/v1/set-rating/show-by-recipe", ratings.AverageByRecipe)

	// Optional-auth comment listing (returns is_liked when bearer token present)
	route.Middleware(auth.Via(apitokens.User).Optional()).
		Get("/v1/comment/index", comments.Index)

	// Protected routes (Bearer token required)
	route.Middleware(auth.Via(apitokens.User)).Group(func(authed *routing.Router) {
		authed.Get("/v1/user-profile/show/{id}", authapi.ShowProfile)
		authed.Post("/v1/user-profile/update/{id}", authapi.UpdateProfile)

		authed.Post("/v1/comment/handleComment", comments.Store)
		authed.Post("/v1/comment/reaction", comments.React)

		authed.Post("/v1/set-rating/ratings", ratings.Store)
		authed.Get("/v1/set-rating/show-rating", ratings.Show)

		authed.Get("/v1/favorite/profile", favorites.Index)
		authed.Post("/v1/favorite/add", favorites.Store)
		authed.Delete("/v1/favorite/remove", favorites.Destroy)

		authed.Get("/v1/notifications", notifications.Index)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
