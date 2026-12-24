package recipes

import (
	"math"
	"sort"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type indexQuery struct {
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	CategoryID int64  `json:"category_id"`
	Category   string `json:"category"`
	Q          string `json:"q"`
	Name       string `json:"name"`
	Sort       string `json:"sort"`
}

func (f *indexQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.PerPage, rule.Min(1), rule.Max(50)),
		rule.Field(&f.Sort, rule.In("latest", "popular", "rating")),
	)
}

func Index(r *web.Request) *web.Response {
	q := indexQuery{Page: 1, PerPage: 10, Sort: "latest"}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps")
	if q.CategoryID > 0 {
		query = query.WhereEq("recipe_category_id", q.CategoryID)
	}

	if q.Sort == "popular" {
		query = query.OrderByDesc("recipes_view_counts").OrderByDesc("id")
	} else {
		query = query.OrderByDesc("id")
	}

	ingredientTerms := parseIngredientTerms(r)
	hasInMemoryFilter := q.Q != "" || q.Name != "" || q.Category != "" || len(ingredientTerms) > 0 || q.Sort == "rating"

	if !hasInMemoryFilter {
		total, err := query.Count(r)
		if err != nil {
			return web.Fail(err)
		}

		items, err := query.Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Get(r)
		if err != nil {
			return web.Fail(err)
		}

		resources, err := toResources(r, items)
		if err != nil {
			return web.Fail(err)
		}

		return paginatedResponse(resources, q.Page, q.PerPage, total)
	}

	all, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	filtered := make([]models.Recipe, 0, len(all))
	for _, rec := range all {
		if matchesFilters(rec, q, ingredientTerms) {
			filtered = append(filtered, rec)
		}
	}

	resources, err := toResources(r, filtered)
	if err != nil {
		return web.Fail(err)
	}

	if q.Sort == "rating" {
		sort.SliceStable(resources, func(i, j int) bool {
			if resources[i].AverageRating != resources[j].AverageRating {
				return resources[i].AverageRating > resources[j].AverageRating
			}
			if resources[i].ViewCount != resources[j].ViewCount {
				return resources[i].ViewCount > resources[j].ViewCount
			}
			return resources[i].ID > resources[j].ID
		})
	}

	total := len(resources)
	start := min((q.Page-1)*q.PerPage, len(resources))
	end := min(start+q.PerPage, len(resources))

	return paginatedResponse(resources[start:end], q.Page, q.PerPage, total)
}

func Show(r *web.Request) *web.Response {
	rec, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps").
		Find(r, rec.ID)
	if err != nil {
		return web.Fail(err)
	}

	summaries, err := actions.RecipeRatingSummaries(r, []int64{loaded.ID})
	if err != nil {
		return web.Fail(err)
	}
	summary := summaries[loaded.ID]

	return web.JSON(map[string]any{
		"data": loaded.Resource(summary.Average, summary.Count),
	})
}

func toResources(r *web.Request, items []models.Recipe) ([]models.RecipeResource, error) {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}

	summaries, err := actions.RecipeRatingSummaries(r, ids)
	if err != nil {
		return nil, err
	}

	out := make([]models.RecipeResource, 0, len(items))
	for _, item := range items {
		summary := summaries[item.ID]
		out = append(out, item.Resource(summary.Average, summary.Count))
	}

	return out, nil
}

func paginatedResponse(items []models.RecipeResource, page, perPage, total int) *web.Response {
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

func parseIngredientTerms(r *web.Request) []string {
	rawList := r.URL.Query()["ingredients"]
	terms := make([]string, 0, len(rawList))
	for _, raw := range rawList {
		for part := range strings.SplitSeq(raw, ",") {
			if term := strings.ToLower(strings.TrimSpace(part)); term != "" {
				terms = append(terms, term)
			}
		}
	}

	return terms
}

func matchesFilters(rec models.Recipe, q indexQuery, ingredientTerms []string) bool {
	if q.Name != "" {
		term := strings.ToLower(q.Name)
		if !containsTitle(rec, term) {
			return false
		}
	}

	if q.Category != "" {
		term := strings.ToLower(q.Category)
		if rec.RecipeCategory == nil ||
			(!strings.Contains(strings.ToLower(rec.RecipeCategory.RecipeCategoriesEn), term) &&
				!strings.Contains(strings.ToLower(rec.RecipeCategory.RecipeCategoriesKm), term)) {
			return false
		}
	}

	if q.Q != "" {
		term := strings.ToLower(q.Q)
		if !containsTitle(rec, term) && !containsIngredient(rec, term) {
			return false
		}
	}

	for _, term := range ingredientTerms {
		if !containsIngredient(rec, term) {
			return false
		}
	}

	return true
}

func containsTitle(rec models.Recipe, term string) bool {
	return strings.Contains(strings.ToLower(rec.RecipesTitleEn), term) ||
		strings.Contains(strings.ToLower(rec.RecipesTitleKm), term)
}

func containsIngredient(rec models.Recipe, term string) bool {
	for _, ing := range rec.Ingredients {
		if strings.Contains(strings.ToLower(ing.IngredientsNameEn), term) ||
			strings.Contains(strings.ToLower(ing.IngredientsNameKm), term) {
			return true
		}
	}

	return false
}
