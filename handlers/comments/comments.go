package comments

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeInput struct {
	Content         string `json:"content"`
	ParentCommentID *int64 `json:"parent_comment_id"`
}

func (f *storeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Content, rule.Required, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.Comment]().
		With("user").
		WhereEq("recipe_id", recipe.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	likedSet := map[int64]bool{}
	if current := models.CurrentUser(r); current != nil {
		reactions, err := model.Query[models.CommentReaction]().
			WhereEq("user_id", current.ID).
			WhereEq("is_liked", true).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, rx := range reactions {
			likedSet[rx.CommentID] = true
		}
	}

	out := make([]models.CommentResource, 0, len(items))
	for _, comment := range items {
		out = append(out, comment.Resource(likedSet[comment.ID]))
	}

	return web.JSON(map[string]any{
		"data": out,
	})
}

func Store(r *web.Request) *web.Response {
	recipe, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storeInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	comment := models.Comment{
		RecipeID:        recipe.ID,
		UserID:          user.ID,
		ParentCommentID: form.ParentCommentID,
		Contents:        form.Content,
		User:            user,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"message": "Comment posted.",
		"data":    comment.Resource(false),
	})
}
