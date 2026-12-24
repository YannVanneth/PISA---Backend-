package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data": items,
	})
}
