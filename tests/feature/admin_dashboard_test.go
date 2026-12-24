package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminDashboardAuthAndManagement(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Guests are redirected to /login
	client.Get("/admin").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Admin/Login")

	admin, err := factories.User.Create(ctx, func(u *models.User) {
		u.Email = "admin@pisa.app"
		u.FirstName = "PISA"
		u.LastName = "Admin"
		u.IsVerified = 1
	})
	if err != nil {
		t.Fatal(err)
	}

	authed := client.ActingAs(&admin)

	// Overview dashboard renders with stats
	authed.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard")

	// Category create -> list -> update -> delete
	authed.Post("/admin/categories", url.Values{
		"name_en": {"Curry"},
		"name_km": {"ការី"},
	}).AssertRedirect("/admin/categories")

	cat, err := model.Query[models.RecipeCategory]().WhereEq("recipe_categories_en", "Curry").First(ctx)
	if err != nil {
		t.Fatalf("expected created category: %v", err)
	}

	authed.Get("/admin/categories").AssertOK().AssertInertia("Admin/Categories/Index")
	authed.Put(fmt.Sprintf("/admin/categories/%d", cat.ID), url.Values{
		"name_en": {"Khmer Curry"},
		"name_km": {"ការីខ្មែរ"},
	}).AssertRedirect("/admin/categories")

	// Recipe create with ingredients & steps -> list -> edit -> update -> delete
	authed.Get("/admin/recipes/create").AssertOK().AssertInertia("Admin/Recipes/Form")
	authed.Post("/admin/recipes", url.Values{
		"category_id":      {strconv.FormatInt(cat.ID, 10)},
		"title_en":         {"Red Khmer Curry"},
		"title_km":         {"ការីក្រហម"},
		"description_en":   {"Rich coconut curry."},
		"duration":         {"40"},
		"image_urls_text":  {"https://example.com/curry.jpg"},
		"ingredients_json": {`[{"name_en":"Chicken","name_km":"សាច់មាន់","quantity":"500","unit_en":"g","unit_km":"ក្រាម"}]`},
		"steps_json":       {`[{"step_number":1,"instruction_en":"Simmer paste with coconut milk.","instruction_km":"រំងាស់គ្រឿងជាមួយខ្ទិះដូង។"}]`},
	}).AssertRedirect("/admin/recipes")

	rec, err := model.Query[models.Recipe]().
		With("ingredients", "cooking_steps").
		WhereEq("recipes_title_en", "Red Khmer Curry").
		First(ctx)
	if err != nil {
		t.Fatalf("expected created recipe: %v", err)
	}
	if len(rec.Ingredients) != 1 || len(rec.CookingSteps) != 1 {
		t.Fatalf("expected 1 ingredient and 1 step, got %d and %d", len(rec.Ingredients), len(rec.CookingSteps))
	}

	authed.Get("/admin/recipes").AssertOK().AssertInertia("Admin/Recipes/Index")
	authed.Get(fmt.Sprintf("/admin/recipes/%d/edit", rec.ID)).AssertOK().AssertInertia("Admin/Recipes/Form")
	authed.Put(fmt.Sprintf("/admin/recipes/%d", rec.ID), url.Values{
		"category_id":      {strconv.FormatInt(cat.ID, 10)},
		"title_en":         {"Khmer Red Curry Updated"},
		"duration":         {"45"},
		"ingredients_json": {`[{"name_en":"Chicken","quantity":"600","unit_en":"g"}]`},
		"steps_json":       {`[{"step_number":1,"instruction_en":"Simmer slowly."}]`},
	}).AssertRedirect("/admin/recipes")

	// Users, Comments, Notifications pages & actions
	authed.Get("/admin/users").AssertOK().AssertInertia("Admin/Users/Index")
	authed.Get("/admin/comments").AssertOK().AssertInertia("Admin/Comments/Index")
	authed.Get("/admin/notifications").AssertOK().AssertInertia("Admin/Notifications/Index")

	authed.Post("/admin/notifications", url.Values{
		"title":   {"New Dish!"},
		"message": {"Try our updated Khmer Red Curry."},
		"type":    {"announcement"},
	}).AssertRedirect("/admin/notifications")

	notifCount, err := model.Query[models.Notification]().WhereEq("user_id", admin.ID).Count(ctx)
	if err != nil || notifCount != 1 {
		t.Fatalf("expected 1 broadcast notification, got %d (err=%v)", notifCount, err)
	}

	// Delete recipe & category cleanly
	authed.Delete(fmt.Sprintf("/admin/recipes/%d", rec.ID)).AssertRedirect("/admin/recipes")
	authed.Delete(fmt.Sprintf("/admin/categories/%d", cat.ID)).AssertRedirect("/admin/categories")
}
