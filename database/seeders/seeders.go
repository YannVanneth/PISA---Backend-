package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	chef, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "PISA Chef"
		user.FirstName = "PISA"
		user.LastName = "Chef"
		user.Email = "chef@pisa.app"
		user.IsVerified = 1
	})
	if err != nil {
		return err
	}

	reviewer, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Sokha Chan"
		user.FirstName = "Sokha"
		user.LastName = "Chan"
		user.Email = "sokha@pisa.app"
		user.IsVerified = 1
	})
	if err != nil {
		return err
	}

	soup := models.RecipeCategory{RecipeCategoriesEn: "Soup", RecipeCategoriesKm: "សម្លរ"}
	stirFry := models.RecipeCategory{RecipeCategoriesEn: "Stir-Fry", RecipeCategoriesKm: "ឆា"}
	grill := models.RecipeCategory{RecipeCategoriesEn: "Grill", RecipeCategoriesKm: "អាំង"}
	dessert := models.RecipeCategory{RecipeCategoriesEn: "Dessert", RecipeCategoriesKm: "បង្អែម"}
	for _, cat := range []*models.RecipeCategory{&soup, &stirFry, &grill, &dessert} {
		if err := model.Create(ctx, cat); err != nil {
			return err
		}
	}

	amok := models.Recipe{
		RecipeCategoryID:     soup.ID,
		RecipesTitleEn:       "Fish Amok (Amok Trey)",
		RecipesTitleKm:       "អាម៉ុកត្រី",
		RecipesDescriptionEn: "Cambodia's fragrant steamed fish curry infused with kroeung paste and coconut milk.",
		RecipesDescriptionKm: "ម្ហូបប្រពៃណីខ្មែរដ៏ល្បីល្បាញ មានក្លិនឈ្ងុយគ្រឿង និងខ្ទិះដូង។",
		RecipesImageURL:      `["https://images.unsplash.com/photo-1562967916-eb82221dfb92?w=800"]`,
		RecipesDuration:      "35",
		RecipesViewCounts:    1240,
	}
	if err := model.Create(ctx, &amok); err != nil {
		return err
	}

	for _, ing := range []*models.Ingredient{
		{RecipeID: amok.ID, IngredientsNameEn: "White fish fillet", IngredientsNameKm: "សាច់ត្រី", IngredientsQuantity: "400", IngredientsUnitEn: "g", IngredientsUnitKm: "ក្រាម"},
		{RecipeID: amok.ID, IngredientsNameEn: "Coconut milk", IngredientsNameKm: "ខ្ទិះដូង", IngredientsQuantity: "250", IngredientsUnitEn: "ml", IngredientsUnitKm: "មីលីលីត្រ"},
		{RecipeID: amok.ID, IngredientsNameEn: "Kroeung paste", IngredientsNameKm: "គ្រឿងបុក", IngredientsQuantity: "3", IngredientsUnitEn: "tbsp", IngredientsUnitKm: "ស្លាបព្រា"},
	} {
		if err := model.Create(ctx, ing); err != nil {
			return err
		}
	}

	for _, step := range []*models.CookingStep{
		{RecipeID: amok.ID, StepsNumber: 1, CookingInstructionEn: "Whisk kroeung paste, coconut milk, fish sauce, and palm sugar together.", CookingInstructionKm: "លាយគ្រឿងបុក ខ្ទិះដូង ទឹកត្រី និងស្ករត្នោតឱ្យសព្វ។"},
		{RecipeID: amok.ID, StepsNumber: 2, CookingInstructionEn: "Fold in sliced fish gently and steam for 20 minutes.", CookingInstructionKm: "ដាក់សាច់ត្រីចូល រួចចំហុយរយៈពេល ២០ នាទី។"},
	} {
		if err := model.Create(ctx, step); err != nil {
			return err
		}
	}

	lokLak := models.Recipe{
		RecipeCategoryID:     stirFry.ID,
		RecipesTitleEn:       "Beef Lok Lak",
		RecipesTitleKm:       "ឆាឡុកឡាក់សាច់គោ",
		RecipesDescriptionEn: "Savory stir-fried marinated beef served with Kampot pepper lime dipping sauce.",
		RecipesDescriptionKm: "សាច់គោប្រឡាក់ឆាឈ្ងុយ ញ៉ាំជាមួយទឹកម្រេចក្រូចឆ្មារ។",
		RecipesImageURL:      `["https://images.unsplash.com/photo-1544025162-d76694265947?w=800"]`,
		RecipesDuration:      "20",
		RecipesViewCounts:    980,
	}
	if err := model.Create(ctx, &lokLak); err != nil {
		return err
	}

	if err := model.Create(ctx, &models.Ingredient{
		RecipeID:            lokLak.ID,
		IngredientsNameEn:   "Beef sirloin",
		IngredientsNameKm:   "សាច់គោផុយ",
		IngredientsQuantity: "350",
		IngredientsUnitEn:   "g",
		IngredientsUnitKm:   "ក្រាម",
	}); err != nil {
		return err
	}

	for _, rating := range []*models.Rating{
		{RecipeID: amok.ID, UserID: chef.ID, RatingValue: 5},
		{RecipeID: amok.ID, UserID: reviewer.ID, RatingValue: 5},
		{RecipeID: lokLak.ID, UserID: reviewer.ID, RatingValue: 4},
	} {
		if err := model.Create(ctx, rating); err != nil {
			return err
		}
	}

	for _, comment := range []*models.Comment{
		{RecipeID: amok.ID, UserID: reviewer.ID, Contents: "Authentic kroeung aroma! My family loved this Fish Amok recipe.", ReactCount: 12},
		{RecipeID: lokLak.ID, UserID: chef.ID, Contents: "Tip: Use freshly cracked Kampot black pepper for the lime dipping sauce.", ReactCount: 8},
	} {
		if err := model.Create(ctx, comment); err != nil {
			return err
		}
	}

	if err := model.Create(ctx, &models.Favorite{
		RecipeID:       amok.ID,
		UserID:         reviewer.ID,
		FavoriteStatus: 1,
	}); err != nil {
		return err
	}

	for _, notif := range []*models.Notification{
		{UserID: chef.ID, Title: "Welcome to PISA Studio", Message: "Your Khmer recipe catalog is ready to manage.", Date: "2026-12-24", Time: "09:00", Type: "announcement"},
		{UserID: reviewer.ID, Title: "New Recipe Featured", Message: "Fish Amok (Amok Trey) is trending this week!", Date: "2026-12-24", Time: "14:30", Type: "announcement"},
	} {
		if err := model.Create(ctx, notif); err != nil {
			return err
		}
	}

	return nil
}
