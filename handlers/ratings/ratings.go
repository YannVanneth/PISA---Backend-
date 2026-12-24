package ratings

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ratingQuery struct {
	RecipesID   int64 `json:"recipes_id"`
	ProfileID   int64 `json:"profile_id"`
	RatingValue int64 `json:"rating_value"`
}

func Store(r *web.Request) *web.Response {
	q, err := r.Query[ratingQuery]()
	if err != nil || q.RecipesID <= 0 || q.RatingValue < 1 || q.RatingValue > 5 {
		return web.JSON(map[string]any{"message": "Invalid rating parameters"}).WithStatus(http.StatusBadRequest)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Rating]().
		WhereEq("recipe_id", q.RecipesID).
		WhereEq("user_id", user.ID).
		First(r)

	if err != nil {
		rating := models.Rating{
			RecipeID:    q.RecipesID,
			UserID:      user.ID,
			RatingValue: q.RatingValue,
		}
		if err := model.Create(r, &rating); err != nil {
			return web.Fail(err)
		}
	} else {
		existing.RatingValue = q.RatingValue
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{
		"message":      "Rating saved",
		"recipes_id":   q.RecipesID,
		"rating_value": q.RatingValue,
	})
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[ratingQuery]()
	if err != nil || q.RecipesID <= 0 {
		return web.JSON([]any{})
	}

	query := model.Query[models.Rating]().With("user").WhereEq("recipe_id", q.RecipesID)
	if q.ProfileID > 0 {
		query = query.WhereEq("user_id", q.ProfileID)
	}

	items, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items)
}

func AverageByRecipe(r *web.Request) *web.Response {
	q, err := r.Query[ratingQuery]()
	if err != nil || q.RecipesID <= 0 {
		return web.JSON(map[string]any{"average_rating": 0.0})
	}

	items, err := model.Query[models.Rating]().WhereEq("recipe_id", q.RecipesID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(items) == 0 {
		return web.JSON(map[string]any{"average_rating": 0.0})
	}

	var sum int64
	for _, item := range items {
		sum += item.RatingValue
	}

	return web.JSON(map[string]any{
		"recipes_id":     q.RecipesID,
		"average_rating": float64(sum) / float64(len(items)),
		"count":          len(items),
	})
}
