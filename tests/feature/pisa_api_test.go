package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPisaV1APIWorkflow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Register a new user
	regBody := client.PostJSON("/api/v1/auth/register", map[string]any{
		"email":      "Sokha@PISA.app",
		"first_name": "Sokha",
		"last_name":  "Chan",
		"password":   "secret1234",
	}).AssertCreated().JSON[struct {
		Data struct {
			Token string `json:"token"`
			User  struct {
				ID         int64  `json:"id"`
				Email      string `json:"email"`
				IsVerified bool   `json:"is_verified"`
			} `json:"user"`
		} `json:"data"`
	}]()
	if regBody.Data.Token == "" || regBody.Data.User.ID == 0 || regBody.Data.User.Email != "sokha@pisa.app" || regBody.Data.User.IsVerified {
		t.Fatalf("unexpected register response: %+v", regBody)
	}

	// Duplicate registration returns 409 Conflict
	client.PostJSON("/api/v1/auth/register", map[string]any{
		"email":      "sokha@pisa.app",
		"first_name": "Sokha",
		"last_name":  "Chan",
		"password":   "secret1234",
	}).AssertStatus(409)

	// 2. Send & verify OTP
	client.PostJSON("/api/v1/auth/otp/send", map[string]any{
		"email":   "sokha@pisa.app",
		"purpose": "register",
	}).AssertOK()

	userRow, err := model.Query[models.User]().Find(ctx, regBody.Data.User.ID)
	if err != nil || userRow.OTPCode == nil {
		t.Fatalf("expected otp code to be stored: %v", err)
	}

	verifyBody := client.PostJSON("/api/v1/auth/otp/verify", map[string]any{
		"email":    "sokha@pisa.app",
		"otp_code": *userRow.OTPCode,
	}).AssertOK().JSON[struct {
		Data struct {
			Token string `json:"token"`
			User  struct {
				ID         int64 `json:"id"`
				IsVerified bool  `json:"is_verified"`
			} `json:"user"`
		} `json:"data"`
	}]()
	if verifyBody.Data.Token == "" || !verifyBody.Data.User.IsVerified {
		t.Fatalf("expected verified user and fresh token, got %+v", verifyBody)
	}

	// 3. Login with email & password
	loginBody := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "sokha@pisa.app",
		"password": "secret1234",
	}).AssertOK().JSON[struct {
		Data struct {
			Token string `json:"token"`
			User  struct {
				ID int64 `json:"id"`
			} `json:"user"`
		} `json:"data"`
	}]()
	if loginBody.Data.Token == "" {
		t.Fatal("expected bearer token from login")
	}

	authed := client.WithHeader("Authorization", "Bearer "+loginBody.Data.Token)

	// 4. Fetch & update authenticated user profile (singleton /profile)
	authed.GetJSON("/api/v1/profile").AssertOK()

	profileBody := authed.PatchJSON("/api/v1/profile", map[string]any{
		"first_name": "Sokha Updated",
	}).AssertOK().JSON[struct {
		Data struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		} `json:"data"`
	}]()
	if profileBody.Data.FirstName != "Sokha Updated" || profileBody.Data.LastName != "Chan" {
		t.Fatalf("unexpected updated profile: %+v", profileBody)
	}

	// 5. Seed category, recipe, ingredient, and query unified recipes + detail + catalog
	cat := models.RecipeCategory{RecipeCategoriesEn: "Soup", RecipeCategoriesKm: "សម្លរ"}
	if err := model.Create(ctx, &cat); err != nil {
		t.Fatal(err)
	}
	rec := models.Recipe{
		RecipeCategoryID: cat.ID,
		RecipesTitleEn:   "Fish Amok",
		RecipesTitleKm:   "អាម៉ុកត្រី",
		RecipesImageURL:  `["https://example.com/amok.jpg"]`,
		RecipesDuration:  "30",
	}
	if err := model.Create(ctx, &rec); err != nil {
		t.Fatal(err)
	}
	ing := models.Ingredient{
		RecipeID:          rec.ID,
		IngredientsNameEn: "Coconut milk",
		IngredientsNameKm: "ខ្ទិះដូង",
	}
	if err := model.Create(ctx, &ing); err != nil {
		t.Fatal(err)
	}

	listBody := client.GetJSON("/api/v1/recipes?page=1&per_page=10&name=Amok").AssertOK().JSON[struct {
		Data []struct {
			ID        int64    `json:"id"`
			TitleEn   string   `json:"title_en"`
			ImageURLs []string `json:"image_urls"`
		} `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}]()
	if len(listBody.Data) != 1 || listBody.Data[0].TitleEn != "Fish Amok" || len(listBody.Data[0].ImageURLs) != 1 {
		t.Fatalf("unexpected recipe list: %+v", listBody)
	}

	client.GetJSON(fmt.Sprintf("/api/v1/recipes/%d", rec.ID)).AssertOK()
	client.GetJSON("/api/v1/recipes?ingredients=coconut").AssertOK()
	client.GetJSON("/api/v1/categories").AssertOK()
	client.GetJSON("/api/v1/ingredients").AssertOK()

	// 6. Favorites add, list, remove
	authed.PostJSON("/api/v1/favorites", map[string]any{
		"recipe_id": rec.ID,
	}).AssertCreated()

	favsBody := authed.GetJSON("/api/v1/favorites").AssertOK().JSON[struct {
		Data []struct {
			RecipeID int64 `json:"recipe_id"`
		} `json:"data"`
	}]()
	if len(favsBody.Data) != 1 || favsBody.Data[0].RecipeID != rec.ID {
		t.Fatalf("unexpected favorites: %+v", favsBody)
	}

	authed.DeleteJSON(fmt.Sprintf("/api/v1/favorites/%d", rec.ID), nil).AssertNoContent()

	// 7. Post comment, react, list
	commentBody := authed.PostJSON(fmt.Sprintf("/api/v1/recipes/%d/comments", rec.ID), map[string]any{
		"content": "Delicious Khmer classic!",
	}).AssertCreated().JSON[struct {
		Data struct {
			ID      int64  `json:"id"`
			Content string `json:"content"`
		} `json:"data"`
	}]()
	if commentBody.Data.ID == 0 || commentBody.Data.Content != "Delicious Khmer classic!" {
		t.Fatalf("unexpected comment response: %+v", commentBody)
	}

	reactBody := authed.PutJSON(fmt.Sprintf("/api/v1/comments/%d/reaction", commentBody.Data.ID), map[string]any{
		"is_liked": true,
	}).AssertOK().JSON[struct {
		Data struct {
			IsLiked    bool  `json:"is_liked"`
			ReactCount int64 `json:"react_count"`
		} `json:"data"`
	}]()
	if !reactBody.Data.IsLiked || reactBody.Data.ReactCount != 1 {
		t.Fatalf("unexpected reaction response: %+v", reactBody)
	}

	authed.GetJSON(fmt.Sprintf("/api/v1/recipes/%d/comments", rec.ID)).AssertOK()

	// 8. Submit rating and check summary
	ratingBody := authed.PutJSON(fmt.Sprintf("/api/v1/recipes/%d/rating", rec.ID), map[string]any{
		"rating_value": 5,
	}).AssertOK().JSON[struct {
		Data struct {
			AverageRating float64 `json:"average_rating"`
			RatingCount   int     `json:"rating_count"`
			UserRating    *int64  `json:"user_rating"`
		} `json:"data"`
	}]()
	if ratingBody.Data.AverageRating != 5.0 || ratingBody.Data.RatingCount != 1 || ratingBody.Data.UserRating == nil || *ratingBody.Data.UserRating != 5 {
		t.Fatalf("unexpected rating response: %+v", ratingBody)
	}

	client.GetJSON(fmt.Sprintf("/api/v1/recipes/%d/rating", rec.ID)).AssertOK()

	// 9. Notifications list + mark read
	notif := models.Notification{
		UserID:  loginBody.Data.User.ID,
		Title:   "Welcome",
		Message: "Welcome to PISA!",
		Type:    "announcement",
	}
	if err := model.Create(ctx, &notif); err != nil {
		t.Fatal(err)
	}

	authed.GetJSON("/api/v1/notifications").AssertOK()
	authed.PatchJSON(fmt.Sprintf("/api/v1/notifications/%d", notif.ID), nil).AssertOK()
	authed.PostJSON("/api/v1/notifications/reads", nil).AssertNoContent()

	// 10. Logout revokes token
	authed.DeleteJSON("/api/v1/auth/logout", nil).AssertNoContent()
	authed.GetJSON("/api/v1/profile").AssertStatus(401)
}

func TestExpiredOTPIsRejected(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.PostJSON("/api/v1/auth/register", map[string]any{
		"email":      "expired@pisa.app",
		"first_name": "Dara",
		"last_name":  "Kim",
		"password":   "secret1234",
	}).AssertCreated()

	user, err := model.Query[models.User]().WhereEq("email", "expired@pisa.app").First(ctx)
	if err != nil || user.OTPCode == nil {
		t.Fatalf("expected user with otp: %v", err)
	}

	client.Travel(20 * time.Minute)

	client.PostJSON("/api/v1/auth/otp/verify", map[string]any{
		"email":    "expired@pisa.app",
		"otp_code": *user.OTPCode,
	}).AssertStatus(422)
}
