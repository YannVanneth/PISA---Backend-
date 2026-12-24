package admincomments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type commentModerationItem struct {
	models.CommentResource
	RecipeTitle string `json:"recipe_title"`
}

func Index(r *web.Request) *web.Response {
	comments, err := model.Query[models.Comment]().
		With("user").
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recipes, err := model.Query[models.Recipe]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	titles := make(map[int64]string, len(recipes))
	for _, rec := range recipes {
		titles[rec.ID] = rec.RecipesTitleEn
	}

	items := make([]commentModerationItem, 0, len(comments))
	for _, c := range comments {
		items = append(items, commentModerationItem{
			CommentResource: c.Resource(false),
			RecipeTitle:     titles[c.RecipeID],
		})
	}

	return inertia.Render("Admin/Comments/Index", inertia.Props{
		"comments": items,
	})
}

func Destroy(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Comment removed.")

	return web.RedirectRoute("admin.comments.index")
}
