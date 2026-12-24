package favorites

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type storeInput struct {
	RecipeID int64 `json:"recipe_id"`
}

func (f *storeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RecipeID, rule.Required, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.Favorite]().
		With("recipe.recipe_category", "recipe.ingredients", "recipe.cooking_steps").
		WhereEq("user_id", user.ID).
		WhereEq("favorite_status", 1).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recipeIDs := make([]int64, 0, len(items))
	for _, item := range items {
		recipeIDs = append(recipeIDs, item.RecipeID)
	}
	summaries, err := actions.RecipeRatingSummaries(r, recipeIDs)
	if err != nil {
		return web.Fail(err)
	}

	out := make([]models.FavoriteResource, 0, len(items))
	for _, item := range items {
		summary := summaries[item.RecipeID]
		out = append(out, item.Resource(summary.Average, summary.Count))
	}

	return web.JSON(map[string]any{
		"data": out,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeInput]()
	if err != nil {
		return web.Fail(err)
	}

	recipe, err := model.Query[models.Recipe]().Find(r, form.RecipeID)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Favorite]().
		WhereEq("recipe_id", recipe.ID).
		WhereEq("user_id", user.ID).
		First(r)

	if err != nil {
		fav := models.Favorite{
			RecipeID:       recipe.ID,
			UserID:         user.ID,
			FavoriteStatus: 1,
		}
		if err := model.Create(r, &fav); err != nil {
			return web.Fail(err)
		}

		return web.Created(map[string]any{
			"message": "Added to favorites.",
			"data":    fav.Resource(0, 0),
		})
	}

	existing.FavoriteStatus = 1
	if err := model.Save(r, &existing); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Added to favorites.",
		"data":    existing.Resource(0, 0),
	})
}

func Destroy(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.Favorite]().
		WhereEq("recipe_id", recipe.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err == nil {
		if err := model.Delete(r, &existing); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
