package models

import (
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/model"
)

type RecipeCategory struct {
	model.Model

	ID                 int64     `json:"id"`
	RecipeCategoriesEn string    `json:"name_en"`
	RecipeCategoriesKm string    `json:"name_km" db:",default"`
	ImageURL           *string   `json:"image_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Recipe struct {
	model.Model

	ID                   int64     `json:"id"`
	RecipeCategoryID     int64     `json:"category_id"`
	RecipesTitleEn       string    `json:"title_en"`
	RecipesTitleKm       string    `json:"title_km" db:",default"`
	RecipesDescriptionEn string    `json:"description_en" db:",default"`
	RecipesDescriptionKm string    `json:"description_km" db:",default"`
	RecipesImageURL      string    `json:"-" db:",default"`
	RecipesVideoURL      string    `json:"video_url" db:",default"`
	RecipesViewCounts    int64     `json:"view_count" db:",default"`
	RecipesDuration      string    `json:"duration" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	RecipeCategory *RecipeCategory `json:"category,omitzero" model:"belongs_to"`
	Ingredients    []Ingredient    `json:"ingredients,omitzero" model:"has_many"`
	CookingSteps   []CookingStep   `json:"cooking_steps,omitzero" model:"has_many"`
}

type RecipeResource struct {
	ID            int64           `json:"id"`
	TitleEn       string          `json:"title_en"`
	TitleKm       string          `json:"title_km"`
	DescriptionEn string          `json:"description_en"`
	DescriptionKm string          `json:"description_km"`
	ImageURLs     []string        `json:"image_urls"`
	VideoURL      string          `json:"video_url"`
	ViewCount     int64           `json:"view_count"`
	Duration      string          `json:"duration"`
	AverageRating float64         `json:"average_rating"`
	RatingCount   int             `json:"rating_count"`
	Category      *RecipeCategory `json:"category,omitempty"`
	Ingredients   []Ingredient    `json:"ingredients"`
	CookingSteps  []CookingStep   `json:"cooking_steps"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (rec Recipe) ImageURLs() []string {
	raw := strings.TrimSpace(rec.RecipesImageURL)
	if raw == "" {
		return []string{}
	}

	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err == nil {
		out := make([]string, 0, len(list))
		for _, item := range list {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out
	}

	return []string{raw}
}

func (rec Recipe) Resource(avgRating float64, ratingCount int) RecipeResource {
	ingredients := rec.Ingredients
	if ingredients == nil {
		ingredients = []Ingredient{}
	}
	steps := rec.CookingSteps
	if steps == nil {
		steps = []CookingStep{}
	}

	return RecipeResource{
		ID:            rec.ID,
		TitleEn:       rec.RecipesTitleEn,
		TitleKm:       rec.RecipesTitleKm,
		DescriptionEn: rec.RecipesDescriptionEn,
		DescriptionKm: rec.RecipesDescriptionKm,
		ImageURLs:     rec.ImageURLs(),
		VideoURL:      rec.RecipesVideoURL,
		ViewCount:     rec.RecipesViewCounts,
		Duration:      rec.RecipesDuration,
		AverageRating: avgRating,
		RatingCount:   ratingCount,
		Category:      rec.RecipeCategory,
		Ingredients:   ingredients,
		CookingSteps:  steps,
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
	}
}

type Ingredient struct {
	model.Model

	ID                  int64     `json:"id"`
	RecipeID            int64     `json:"recipe_id"`
	IngredientsNameEn   string    `json:"name_en"`
	IngredientsNameKm   string    `json:"name_km" db:",default"`
	IngredientsQuantity string    `json:"quantity" db:",default"`
	IngredientsUnitEn   string    `json:"unit_en" db:",default"`
	IngredientsUnitKm   string    `json:"unit_km" db:",default"`
	IngredientsImageURL string    `json:"image_url" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type CookingStep struct {
	model.Model

	ID                   int64     `json:"id"`
	RecipeID             int64     `json:"recipe_id"`
	StepsNumber          int64     `json:"step_number"`
	CookingInstructionEn string    `json:"instruction_en"`
	CookingInstructionKm string    `json:"instruction_km" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Comment struct {
	model.Model

	ID              int64     `json:"id"`
	RecipeID        int64     `json:"recipe_id"`
	UserID          int64     `json:"-"`
	ParentCommentID *int64    `json:"parent_comment_id"`
	ReactCount      int64     `json:"react_count" db:",default"`
	Contents        string    `json:"content"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User *User `json:"author,omitzero" model:"belongs_to"`
}

type CommentResource struct {
	ID              int64         `json:"id"`
	RecipeID        int64         `json:"recipe_id"`
	ParentCommentID *int64        `json:"parent_comment_id"`
	Author          *UserResource `json:"author,omitempty"`
	Content         string        `json:"content"`
	ReactCount      int64         `json:"react_count"`
	IsLiked         bool          `json:"is_liked"`
	CreatedAt       time.Time     `json:"created_at"`
}

func (c Comment) Resource(isLiked bool) CommentResource {
	var author *UserResource
	if c.User != nil {
		res := c.User.Resource()
		author = &res
	}

	return CommentResource{
		ID:              c.ID,
		RecipeID:        c.RecipeID,
		ParentCommentID: c.ParentCommentID,
		Author:          author,
		Content:         c.Contents,
		ReactCount:      c.ReactCount,
		IsLiked:         isLiked,
		CreatedAt:       c.CreatedAt,
	}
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

	ID          int64     `json:"id"`
	RecipeID    int64     `json:"recipe_id"`
	UserID      int64     `json:"user_id"`
	RatingValue int64     `json:"rating_value"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

type Favorite struct {
	model.Model

	ID             int64     `json:"id"`
	RecipeID       int64     `json:"recipe_id"`
	UserID         int64     `json:"user_id"`
	FavoriteStatus int64     `json:"-" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Recipe *Recipe `json:"recipe,omitzero" model:"belongs_to"`
}

type FavoriteResource struct {
	ID        int64           `json:"id"`
	RecipeID  int64           `json:"recipe_id"`
	UserID    int64           `json:"user_id"`
	Recipe    *RecipeResource `json:"recipe,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

func (f Favorite) Resource(avgRating float64, ratingCount int) FavoriteResource {
	var recipe *RecipeResource
	if f.Recipe != nil {
		res := f.Recipe.Resource(avgRating, ratingCount)
		recipe = &res
	}

	return FavoriteResource{
		ID:        f.ID,
		RecipeID:  f.RecipeID,
		UserID:    f.UserID,
		Recipe:    recipe,
		CreatedAt: f.CreatedAt,
	}
}

type Notification struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Date      string    `json:"date" db:",default"`
	Time      string    `json:"time" db:",default"`
	IsRead    int64     `json:"-" db:",default"`
	Type      string    `json:"type" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationResource struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Date      string    `json:"date"`
	Time      string    `json:"time"`
	IsRead    bool      `json:"is_read"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

func (n Notification) Resource() NotificationResource {
	return NotificationResource{
		ID:        n.ID,
		Title:     n.Title,
		Message:   n.Message,
		Date:      n.Date,
		Time:      n.Time,
		IsRead:    n.IsRead == 1,
		Type:      n.Type,
		CreatedAt: n.CreatedAt,
	}
}
