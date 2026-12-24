package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPisaAuthAndRecipeWorkflow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Register a new user
	regBody := client.PostJSON("/api/auth/register", map[string]any{
		"email":      "sokha@pisa.app",
		"first_name": "Sokha",
		"last_name":  "Chan",
		"password":   "secret1234",
	}).AssertCreated().JSON[struct {
		IsAvailable   bool   `json:"is_available"`
		Token         string `json:"token"`
		UserProfileID int64  `json:"user_profile_id"`
	}]()
	if !regBody.IsAvailable || regBody.Token == "" || regBody.UserProfileID == 0 {
		t.Fatalf("unexpected register response: %+v", regBody)
	}

	// 2. Login with email & password
	loginBody := client.PostJSON("/api/auth/login", map[string]any{
		"email":    "sokha@pisa.app",
		"password": "secret1234",
	}).AssertOK().JSON[struct {
		Token         string `json:"token"`
		UserProfileID int64  `json:"user_profile_id"`
	}]()
	if loginBody.Token == "" {
		t.Fatal("expected bearer token from login")
	}

	authed := client.WithHeader("Authorization", "Bearer "+loginBody.Token)

	// 3. Fetch & update user profile
	authed.GetJSON(fmt.Sprintf("/api/v1/user-profile/show/%d", loginBody.UserProfileID)).
		AssertOK()

	authed.PostJSON(fmt.Sprintf("/api/v1/user-profile/update/%d", loginBody.UserProfileID), map[string]any{
		"first_name": "Sokha Updated",
	}).AssertOK()

	// 4. Seed a category & recipe and query recipes + search
	cat := models.RecipeCategory{RecipeCategoriesEn: "Soup", RecipeCategoriesKm: "សម្លរ"}
	if err := model.Create(ctx, &cat); err != nil {
		t.Fatal(err)
	}
	rec := models.Recipe{
		RecipeCategoryID: cat.ID,
		RecipesTitleEn:   "Fish Amok",
		RecipesTitleKm:   "អាម៉ុកត្រី",
		RecipesDuration:  "30",
	}
	if err := model.Create(ctx, &rec); err != nil {
		t.Fatal(err)
	}

	client.GetJSON("/api/v1/recipes?page=1&per_page=10").AssertOK()
	client.GetJSON("/api/v1/search/recipes?recipeName=Amok").AssertOK()
	client.GetJSON("/api/v1/recipeCategories").AssertOK()

	// 5. Favorites add, list, remove
	authed.PostJSON("/api/v1/favorite/add", map[string]any{
		"recipes_id":      rec.ID,
		"profile_id":      loginBody.UserProfileID,
		"favorite_status": 1,
	}).AssertCreated()

	authed.GetJSON(fmt.Sprintf("/api/v1/favorite/profile?profile_id=%d", loginBody.UserProfileID)).
		AssertOK()

	authed.DeleteJSON("/api/v1/favorite/remove", map[string]any{
		"recipes_id": rec.ID,
		"profile_id": loginBody.UserProfileID,
	}).AssertOK()

	// 6. Post comment, react, list
	commentBody := authed.PostJSON("/api/v1/comment/handleComment", map[string]any{
		"recipes_id": rec.ID,
		"contents":   "Delicious Khmer classic!",
	}).AssertCreated().JSON[struct {
		Data struct {
			ID int64 `json:"users_comment_id"`
		} `json:"data"`
	}]()

	authed.PostJSON("/api/v1/comment/reaction", map[string]any{
		"comment_id": commentBody.Data.ID,
		"is_liked":   true,
	}).AssertOK()

	authed.GetJSON(fmt.Sprintf("/api/v1/comment/index?recipe_id=%d", rec.ID)).AssertOK()

	// 7. Submit rating and check average
	authed.PostJSON(
		fmt.Sprintf("/api/v1/set-rating/ratings?recipes_id=%d&profile_id=%d&rating_value=5", rec.ID, loginBody.UserProfileID),
		nil,
	).AssertOK()

	avgBody := client.GetJSON(fmt.Sprintf("/api/v1/set-rating/show-by-recipe/?recipes_id=%d", rec.ID)).
		AssertOK().
		JSON[struct {
		AverageRating float64 `json:"average_rating"`
	}]()
	if avgBody.AverageRating != 5.0 {
		t.Fatalf("expected average_rating 5.0, got %v", avgBody.AverageRating)
	}

	// 8. Notifications list
	authed.GetJSON("/api/v1/notifications").AssertOK()
}
