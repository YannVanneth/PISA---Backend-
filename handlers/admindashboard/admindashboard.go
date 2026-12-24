package admindashboard

import (
	"math"
	"sort"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type categoryStat struct {
	ID          int64  `json:"id"`
	NameEn      string `json:"name_en"`
	NameKm      string `json:"name_km"`
	RecipeCount int    `json:"recipe_count"`
}

type ratingBucket struct {
	Stars int `json:"stars"`
	Count int `json:"count"`
}

func Show(r *web.Request) *web.Response {
	allRecipes, err := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allUsers, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allComments, err := model.Query[models.Comment]().
		With("user").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	favoriteCount, err := model.Query[models.Favorite]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	allRatings, err := model.Query[models.Rating]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allNotifications, err := model.Query[models.Notification]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var totalViews int64
	countsByCategory := make(map[int64]int, len(categories))
	recipeTitles := make(map[int64]string, len(allRecipes))
	recipeIDs := make([]int64, 0, len(allRecipes))
	recipesWithKhmer := 0

	for _, rec := range allRecipes {
		totalViews += rec.RecipesViewCounts
		countsByCategory[rec.RecipeCategoryID]++
		recipeTitles[rec.ID] = rec.RecipesTitleEn
		recipeIDs = append(recipeIDs, rec.ID)
		if rec.RecipesTitleKm != "" {
			recipesWithKhmer++
		}
	}

	verifiedUsers := 0
	for _, u := range allUsers {
		if u.IsVerified == 1 {
			verifiedUsers++
		}
	}

	var totalCommentLikes int64
	for _, c := range allComments {
		totalCommentLikes += c.ReactCount
	}

	unreadNotifications := 0
	for _, n := range allNotifications {
		if n.IsRead == 0 {
			unreadNotifications++
		}
	}

	var avgRating float64
	starCounts := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	if len(allRatings) > 0 {
		var sum int64
		for _, rt := range allRatings {
			sum += rt.RatingValue
			if rt.RatingValue >= 1 && rt.RatingValue <= 5 {
				starCounts[int(rt.RatingValue)]++
			}
		}
		avgRating = math.Round((float64(sum)/float64(len(allRatings)))*100) / 100
	}

	ratingDistribution := make([]ratingBucket, 0, 5)
	for stars := 5; stars >= 1; stars-- {
		ratingDistribution = append(ratingDistribution, ratingBucket{
			Stars: stars,
			Count: starCounts[stars],
		})
	}

	summaries, err := actions.RecipeRatingSummaries(r, recipeIDs)
	if err != nil {
		return web.Fail(err)
	}

	recipeResources := make([]models.RecipeResource, 0, len(allRecipes))
	for _, rec := range allRecipes {
		s := summaries[rec.ID]
		recipeResources = append(recipeResources, rec.Resource(s.Average, s.Count))
	}

	topRecipes := append([]models.RecipeResource(nil), recipeResources...)
	sort.SliceStable(topRecipes, func(i, j int) bool {
		if topRecipes[i].ViewCount != topRecipes[j].ViewCount {
			return topRecipes[i].ViewCount > topRecipes[j].ViewCount
		}
		return topRecipes[i].AverageRating > topRecipes[j].AverageRating
	})
	if len(topRecipes) > 6 {
		topRecipes = topRecipes[:6]
	}

	recentCommentsLimit := min(len(allComments), 5)
	recentComments := make([]map[string]any, 0, recentCommentsLimit)
	for _, c := range allComments[:recentCommentsLimit] {
		res := c.Resource(false)
		recentComments = append(recentComments, map[string]any{
			"id":           res.ID,
			"recipe_id":    res.RecipeID,
			"recipe_title": recipeTitles[res.RecipeID],
			"author":       res.Author,
			"content":      res.Content,
			"react_count":  res.ReactCount,
			"created_at":   res.CreatedAt,
		})
	}

	activeCategories := 0
	catStats := make([]categoryStat, 0, len(categories))
	for _, cat := range categories {
		count := countsByCategory[cat.ID]
		if count > 0 {
			activeCategories++
		}
		catStats = append(catStats, categoryStat{
			ID:          cat.ID,
			NameEn:      cat.RecipeCategoriesEn,
			NameKm:      cat.RecipeCategoriesKm,
			RecipeCount: count,
		})
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]any{
			"recipes":              len(allRecipes),
			"recipes_with_khmer":   recipesWithKhmer,
			"total_views":          totalViews,
			"categories":           len(categories),
			"active_categories":    activeCategories,
			"users":                len(allUsers),
			"verified_users":       verifiedUsers,
			"comments":             len(allComments),
			"comment_likes":        totalCommentLikes,
			"favorites":            favoriteCount,
			"ratings":              len(allRatings),
			"average_rating":       avgRating,
			"notifications":        len(allNotifications),
			"unread_notifications": unreadNotifications,
		},
		"topRecipes":         topRecipes,
		"recentComments":     recentComments,
		"categoryStats":      catStats,
		"ratingDistribution": ratingDistribution,
	})
}
