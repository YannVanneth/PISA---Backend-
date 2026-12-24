package favorites

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	ProfileID int64 `json:"profile_id"`
}

type favoriteInput struct {
	RecipesID      int64 `json:"recipes_id"`
	ProfileID      int64 `json:"profile_id"`
	FavoriteStatus int64 `json:"favorite_status"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	q, _ := r.Query[indexQuery]()
	profileID := user.ID
	if q.ProfileID > 0 {
		profileID = q.ProfileID
	}

	items, err := model.Query[models.Favorite]().
		With("recipe.recipe_category", "recipe.ingredients", "recipe.cooking_steps").
		WhereEq("user_id", profileID).
		WhereEq("favorite_status", 1).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": items})
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[favoriteInput]()
	if err != nil || body.RecipesID <= 0 {
		return web.JSON(map[string]any{"message": "Invalid recipe"}).WithStatus(http.StatusBadRequest)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Favorite]().
		WhereEq("recipe_id", body.RecipesID).
		WhereEq("user_id", user.ID).
		First(r)

	if err != nil {
		fav := models.Favorite{
			RecipeID:       body.RecipesID,
			UserID:         user.ID,
			FavoriteStatus: 1,
		}
		if err := model.Create(r, &fav); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"message": "Added to favorites", "data": fav}).WithStatus(http.StatusCreated)
	}

	existing.FavoriteStatus = 1
	if err := model.Save(r, &existing); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"message": "Added to favorites", "data": existing})
}

func Destroy(r *web.Request) *web.Response {
	body, err := r.Bind[favoriteInput]()
	if err != nil || body.RecipesID <= 0 {
		return web.JSON(map[string]any{"message": "Invalid recipe"}).WithStatus(http.StatusBadRequest)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Favorite]().
		WhereEq("recipe_id", body.RecipesID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.JSON(map[string]any{"message": "Favorite removed"})
	}

	if err := model.Delete(r, &existing); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"message": "Favorite removed"})
}
