package reciperatings

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type updateInput struct {
	RatingValue int64 `json:"rating_value"`
}

func (f *updateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RatingValue, rule.Required, rule.Min(1), rule.Max(5)),
	)
}

func Show(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	return ratingResponse(r, recipe.ID, "")
}

func Update(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Rating]().
		WhereEq("recipe_id", recipe.ID).
		WhereEq("user_id", user.ID).
		First(r)

	if err != nil {
		rating := models.Rating{
			RecipeID:    recipe.ID,
			UserID:      user.ID,
			RatingValue: form.RatingValue,
		}
		if err := model.Create(r, &rating); err != nil {
			return web.Fail(err)
		}
	} else {
		existing.RatingValue = form.RatingValue
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
	}

	return ratingResponse(r, recipe.ID, "Rating saved.")
}

func ratingResponse(r *web.Request, recipeID int64, message string) *web.Response {
	summaries, err := actions.RecipeRatingSummaries(r, []int64{recipeID})
	if err != nil {
		return web.Fail(err)
	}
	summary := summaries[recipeID]

	var userRating *int64
	if user := models.CurrentUser(r); user != nil {
		if existing, err := model.Query[models.Rating]().
			WhereEq("recipe_id", recipeID).
			WhereEq("user_id", user.ID).
			First(r); err == nil {
			val := existing.RatingValue
			userRating = &val
		}
	}

	payload := map[string]any{
		"data": map[string]any{
			"recipe_id":      recipeID,
			"average_rating": summary.Average,
			"rating_count":   summary.Count,
			"user_rating":    userRating,
		},
	}
	if message != "" {
		payload["message"] = message
	}

	return web.JSON(payload)
}
