package comments

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	RecipeID int64 `json:"recipe_id"`
}

type storeInput struct {
	RecipesID       int64  `json:"recipes_id"`
	Contents        string `json:"contents"`
	ParentCommentID *int64 `json:"parent_comment_id"`
}

func (f *storeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RecipesID, rule.Required),
		rule.Field(&f.Contents, rule.Required, rule.Max(2000)),
	)
}

type reactInput struct {
	CommentID int64 `json:"comment_id"`
	IsLiked   bool  `json:"is_liked"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[indexQuery]()
	if err != nil || q.RecipeID <= 0 {
		return web.JSON(map[string]any{"data": []any{}})
	}

	items, err := model.Query[models.Comment]().
		With("user").
		WhereEq("recipe_id", q.RecipeID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	likedSet := map[int64]bool{}
	if current != nil {
		reactions, _ := model.Query[models.CommentReaction]().
			WhereEq("user_id", current.ID).
			WhereEq("is_liked", true).
			Get(r)
		for _, rx := range reactions {
			likedSet[rx.CommentID] = true
		}
	}

	out := make([]map[string]any, 0, len(items))
	for _, c := range items {
		var author map[string]any
		if c.User != nil {
			author = c.User.ProfilePayload()
		}
		out = append(out, map[string]any{
			"users_comment_id":  c.ID,
			"recipes_id":        c.RecipeID,
			"profile_id":        author,
			"parent_comment_id": c.ParentCommentID,
			"react_count":       c.ReactCount,
			"contents":          c.Contents,
			"is_liked":          likedSet[c.ID],
			"created_at":        c.CreatedAt,
		})
	}

	return web.JSON(map[string]any{"data": out})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	comment := models.Comment{
		RecipeID:        form.RecipesID,
		UserID:          user.ID,
		ParentCommentID: form.ParentCommentID,
		Contents:        form.Contents,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Comment posted",
		"data": map[string]any{
			"users_comment_id":  comment.ID,
			"recipes_id":        comment.RecipeID,
			"profile_id":        user.ProfilePayload(),
			"parent_comment_id": comment.ParentCommentID,
			"react_count":       comment.ReactCount,
			"contents":          comment.Contents,
			"is_liked":          false,
			"created_at":        comment.CreatedAt,
		},
	}).WithStatus(http.StatusCreated)
}

func React(r *web.Request) *web.Response {
	body, err := r.Bind[reactInput]()
	if err != nil || body.CommentID <= 0 {
		return web.JSON(map[string]any{"message": "Invalid comment"}).WithStatus(http.StatusBadRequest)
	}

	comment, err := model.Query[models.Comment]().Find(r, body.CommentID)
	if err != nil {
		return web.JSON(map[string]any{"message": "Comment not found"}).WithStatus(http.StatusNotFound)
	}

	user := models.CurrentUser(r)
	existing, err := model.Query[models.CommentReaction]().
		WhereEq("comment_id", comment.ID).
		WhereEq("user_id", user.ID).
		First(r)

	wasLiked := err == nil && existing.IsLiked
	if err != nil {
		rx := models.CommentReaction{
			CommentID: comment.ID,
			UserID:    user.ID,
			IsLiked:   body.IsLiked,
		}
		if err := model.Create(r, &rx); err != nil {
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
		"comment_id":  comment.ID,
		"is_liked":    body.IsLiked,
		"react_count": comment.ReactCount,
	})
}
