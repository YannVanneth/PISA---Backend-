package recipes

import (
	"math"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	CategoryID int64  `json:"category_id"`
	SortRating string `json:"sort_rating"`
}

type searchQuery struct {
	Ingredients string `json:"ingredients"`
	RecipeName  string `json:"recipeName"`
	Category    string `json:"category"`
}

func Index(r *web.Request) *web.Response {
	q, _ := r.Query[indexQuery]()
	page := max(q.Page, 1)
	perPage := q.PerPage
	if perPage <= 0 || perPage > 50 {
		perPage = 10
	}

	query := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps")

	if q.CategoryID > 0 {
		query = query.WhereEq("recipe_category_id", q.CategoryID)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	if q.SortRating == "desc" {
		query = query.OrderByDesc("recipes_view_counts").OrderByDesc("id")
	} else {
		query = query.OrderByDesc("id")
	}

	items, err := query.Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lastPage := max(int(math.Ceil(float64(total)/float64(perPage))), 1)

	return web.JSON(map[string]any{
		"data": items,
		"meta": map[string]any{
			"current_page": page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    lastPage,
		},
	})
}

func Categories(r *web.Request) *web.Response {
	items, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items)
}

func Ingredients(r *web.Request) *web.Response {
	items, err := model.Query[models.Ingredient]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items)
}

func SearchAll(r *web.Request) *web.Response {
	q, _ := r.Query[searchQuery]()
	term := strings.ToLower(strings.TrimSpace(q.Ingredients))
	return filterRecipes(r, func(rec models.Recipe) bool {
		if term == "" {
			return true
		}
		if strings.Contains(strings.ToLower(rec.RecipesTitleEn), term) ||
			strings.Contains(strings.ToLower(rec.RecipesTitleKm), term) {
			return true
		}
		for _, ing := range rec.Ingredients {
			if strings.Contains(strings.ToLower(ing.IngredientsNameEn), term) ||
				strings.Contains(strings.ToLower(ing.IngredientsNameKm), term) {
				return true
			}
		}
		return false
	})
}

func SearchByName(r *web.Request) *web.Response {
	q, _ := r.Query[searchQuery]()
	term := strings.ToLower(strings.TrimSpace(q.RecipeName))
	return filterRecipes(r, func(rec models.Recipe) bool {
		return strings.Contains(strings.ToLower(rec.RecipesTitleEn), term) ||
			strings.Contains(strings.ToLower(rec.RecipesTitleKm), term)
	})
}

func SearchByCategory(r *web.Request) *web.Response {
	q, _ := r.Query[searchQuery]()
	term := strings.ToLower(strings.TrimSpace(q.Category))
	return filterRecipes(r, func(rec models.Recipe) bool {
		if rec.RecipeCategory == nil {
			return false
		}
		return strings.Contains(strings.ToLower(rec.RecipeCategory.RecipeCategoriesEn), term) ||
			strings.Contains(strings.ToLower(rec.RecipeCategory.RecipeCategoriesKm), term)
	})
}

func SearchByIngredients(r *web.Request) *web.Response {
	rawList := r.URL.Query()["ingredients"]
	terms := make([]string, 0, len(rawList))
	for _, v := range rawList {
		for part := range strings.SplitSeq(v, ",") {
			if t := strings.ToLower(strings.TrimSpace(part)); t != "" {
				terms = append(terms, t)
			}
		}
	}

	return filterRecipes(r, func(rec models.Recipe) bool {
		if len(terms) == 0 {
			return true
		}
		for _, term := range terms {
			matched := false
			for _, ing := range rec.Ingredients {
				if strings.Contains(strings.ToLower(ing.IngredientsNameEn), term) ||
					strings.Contains(strings.ToLower(ing.IngredientsNameKm), term) {
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
		return true
	})
}

func filterRecipes(r *web.Request, match func(models.Recipe) bool) *web.Response {
	all, err := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	filtered := make([]models.Recipe, 0)
	for _, rec := range all {
		if match(rec) {
			filtered = append(filtered, rec)
		}
	}
	return web.JSON(filtered)
}
