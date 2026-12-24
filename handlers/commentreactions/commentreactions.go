package commentreactions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type updateInput struct {
	IsLiked bool `json:"is_liked"`
}

func Update(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r)
	if err != nil {
		return web.Fail(err)
	}

	body, err := r.Bind[updateInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.CommentReaction]().
		WhereEq("comment_id", comment.ID).
		WhereEq("user_id", user.ID).
		First(r)

	wasLiked := err == nil && existing.IsLiked
	if err != nil {
		reaction := models.CommentReaction{
			CommentID: comment.ID,
			UserID:    user.ID,
			IsLiked:   body.IsLiked,
		}
		if err := model.Create(r, &reaction); err != nil {
			return web.Fail(err)
		}
	} else {
		existing.IsLiked = body.IsLiked
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
	}

	if body.IsLiked && !wasLiked {
		comment.ReactCount++
	} else if !body.IsLiked && wasLiked && comment.ReactCount > 0 {
		comment.ReactCount--
	}

	if err := model.Save(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data": map[string]any{
			"comment_id":  comment.ID,
			"is_liked":    body.IsLiked,
			"react_count": comment.ReactCount,
		},
	})
}
