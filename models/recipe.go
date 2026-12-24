package models

import (
	"time"

	"go.laravel.com/model"
)

type RecipeCategory struct {
	model.Model

	ID                 int64     `json:"recipe_categories_id"`
	RecipeCategoriesEn string    `json:"recipe_categories_en"`
	RecipeCategoriesKm string    `json:"recipe_categories_km" db:",default"`
	ImageURL           *string   `json:"image_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Recipe struct {
	model.Model

	ID                   int64     `json:"recipes_id"`
	RecipeCategoryID     int64     `json:"-"`
	RecipesTitleEn       string    `json:"recipes_title_en"`
	RecipesTitleKm       string    `json:"recipes_title_km" db:",default"`
	RecipesDescriptionEn string    `json:"recipes_description_en" db:",default"`
	RecipesDescriptionKm string    `json:"recipes_description_km" db:",default"`
	RecipesImageURL      string    `json:"recipes_image_url" db:",default"`
	RecipesVideoURL      string    `json:"recipes_video_url" db:",default"`
	RecipesViewCounts    int64     `json:"recipes_view_counts" db:",default"`
	RecipesDuration      string    `json:"recipes_duration" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	RecipeCategory *RecipeCategory `json:"recipe_category,omitzero" model:"belongs_to"`
	Ingredients    []Ingredient    `json:"ingredients,omitzero" model:"has_many"`
	CookingSteps   []CookingStep   `json:"cooking_steps,omitzero" model:"has_many"`
}

type Ingredient struct {
	model.Model

	ID                  int64     `json:"ingredients_id"`
	RecipeID            int64     `json:"recipes_id"`
	IngredientsNameEn   string    `json:"ingredients_name_en"`
	IngredientsNameKm   string    `json:"ingredients_name_km" db:",default"`
	IngredientsQuantity string    `json:"ingredients_quantity" db:",default"`
	IngredientsUnitEn   string    `json:"ingredients_unit_en" db:",default"`
	IngredientsUnitKm   string    `json:"ingredients_unit_km" db:",default"`
	IngredientsImageURL string    `json:"ingredients_image_url" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type CookingStep struct {
	model.Model

	ID                   int64     `json:"-"`
	RecipeID             int64     `json:"recipes_id"`
	StepsNumber          int64     `json:"steps_number"`
	CookingInstructionEn string    `json:"cooking_instruction_en"`
	CookingInstructionKm string    `json:"cooking_instruction_km" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Comment struct {
	model.Model

	ID              int64     `json:"users_comment_id"`
	RecipeID        int64     `json:"recipes_id"`
	UserID          int64     `json:"-"`
	ParentCommentID *int64    `json:"parent_comment_id"`
	ReactCount      int64     `json:"react_count" db:",default"`
	Contents        string    `json:"contents"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User *User `json:"profile_id,omitzero" model:"belongs_to"`
}

type CommentReaction struct {
	model.Model

	ID        int64     `json:"id"`
	CommentID int64     `json:"comment_id"`
	UserID    int64     `json:"user_id"`
	IsLiked   bool      `json:"is_liked" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Rating struct {
	model.Model

	ID          int64     `json:"recipes_rating_id"`
	RecipeID    int64     `json:"recipes_id"`
	UserID      int64     `json:"profile_id"`
	RatingValue int64     `json:"rating_value"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"profile,omitzero" model:"belongs_to"`
}

type Favorite struct {
	model.Model

	ID             int64     `json:"recipes_favorite_id"`
	RecipeID       int64     `json:"recipes_id"`
	UserID         int64     `json:"profile_id"`
	FavoriteStatus int64     `json:"favorite_status" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Recipe *Recipe `json:"recipe,omitzero" model:"belongs_to"`
}

type Notification struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Date      string    `json:"date" db:",default"`
	Time      string    `json:"time" db:",default"`
	IsRead    int64     `json:"is_read" db:",default"`
	Type      string    `json:"type" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
