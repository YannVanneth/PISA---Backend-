package adminrecipes

import (
	"encoding/json"
	"math"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type indexFilters struct {
	Q          string `json:"q"`
	CategoryID int64  `json:"category_id"`
	Page       int    `json:"page"`
}

type ingredientInput struct {
	NameEn   string `json:"name_en"`
	NameKm   string `json:"name_km"`
	Quantity string `json:"quantity"`
	UnitEn   string `json:"unit_en"`
	UnitKm   string `json:"unit_km"`
	ImageURL string `json:"image_url"`
}

type stepInput struct {
	StepNumber    int64  `json:"step_number"`
	InstructionEn string `json:"instruction_en"`
	InstructionKm string `json:"instruction_km"`
}

type recipeForm struct {
	CategoryID      int64       `json:"category_id"`
	TitleEn         string      `json:"title_en"`
	TitleKm         string      `json:"title_km"`
	DescriptionEn   string      `json:"description_en"`
	DescriptionKm   string      `json:"description_km"`
	ImageURLsText   string      `json:"image_urls_text"`
	ImageFile       *web.Upload `json:"image_file"`
	VideoURL        string      `json:"video_url"`
	Duration        string      `json:"duration"`
	IngredientsJSON string      `json:"ingredients_json"`
	StepsJSON       string      `json:"steps_json"`
}

func (f *recipeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Required, rule.Min(1)),
		rule.Field(&f.TitleEn, rule.Required, rule.Max(255)),
		rule.Field(&f.TitleKm, rule.Max(255)),
		rule.Field(&f.VideoURL, rule.Max(500)),
		rule.Field(&f.Duration, rule.Max(50)),
		rule.Field(&f.ImageFile, rule.Image, rule.Max(5120)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := indexFilters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if filters.Page < 1 {
		filters.Page = 1
	}

	query := model.Query[models.Recipe]().
		With("recipe_category", "ingredients", "cooking_steps").
		OrderByDesc("id")
	if filters.CategoryID > 0 {
		query = query.WhereEq("recipe_category_id", filters.CategoryID)
	}

	all, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	term := strings.ToLower(strings.TrimSpace(filters.Q))
	filtered := make([]models.Recipe, 0, len(all))
	for _, rec := range all {
		if term == "" ||
			strings.Contains(strings.ToLower(rec.RecipesTitleEn), term) ||
			strings.Contains(strings.ToLower(rec.RecipesTitleKm), term) {
			filtered = append(filtered, rec)
		}
	}

	const perPage = 12
	total := len(filtered)
	lastPage := max(int(math.Ceil(float64(total)/float64(perPage))), 1)
	if filters.Page > lastPage {
		filters.Page = lastPage
	}
	start := min((filters.Page-1)*perPage, total)
	end := min(start+perPage, total)
	pageItems := filtered[start:end]

	ids := make([]int64, 0, len(pageItems))
	for _, item := range pageItems {
		ids = append(ids, item.ID)
	}
	summaries, err := actions.RecipeRatingSummaries(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]models.RecipeResource, 0, len(pageItems))
	for _, item := range pageItems {
		s := summaries[item.ID]
		resources = append(resources, item.Resource(s.Average, s.Count))
	}

	categories, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Recipes/Index", inertia.Props{
		"recipes":    resources,
		"categories": categories,
		"filters":    filters,
		"meta": map[string]any{
			"current_page": filters.Page,
			"per_page":     perPage,
			"total":        total,
			"last_page":    lastPage,
		},
	})
}

func Create(r *web.Request) *web.Response {
	categories, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Recipes/Form", inertia.Props{
		"categories": categories,
		"recipe":     nil,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[recipeForm]()
	if err != nil {
		return web.Fail(err)
	}

	imageURLs, err := resolveImageURLs(r, form)
	if err != nil {
		return web.Fail(err)
	}

	duration := strings.TrimSpace(form.Duration)
	if duration == "" {
		duration = "15"
	}

	rec := models.Recipe{
		RecipeCategoryID:     form.CategoryID,
		RecipesTitleEn:       form.TitleEn,
		RecipesTitleKm:       form.TitleKm,
		RecipesDescriptionEn: form.DescriptionEn,
		RecipesDescriptionKm: form.DescriptionKm,
		RecipesImageURL:      imageURLs,
		RecipesVideoURL:      form.VideoURL,
		RecipesDuration:      duration,
	}
	if err := model.Create(r, &rec); err != nil {
		return web.Fail(err)
	}

	if err := syncChildren(r, rec.ID, form.IngredientsJSON, form.StepsJSON); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Recipe created successfully.")

	return web.RedirectRoute("admin.recipes.index")
}

func Edit(r *web.Request) *web.Response {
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

	categories, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries, err := actions.RecipeRatingSummaries(r, []int64{loaded.ID})
	if err != nil {
		return web.Fail(err)
	}
	s := summaries[loaded.ID]

	return inertia.Render("Admin/Recipes/Form", inertia.Props{
		"categories": categories,
		"recipe":     loaded.Resource(s.Average, s.Count),
	})
}

func Update(r *web.Request) *web.Response {
	rec, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[recipeForm]()
	if err != nil {
		return web.Fail(err)
	}

	imageURLs, err := resolveImageURLs(r, form)
	if err != nil {
		return web.Fail(err)
	}

	duration := strings.TrimSpace(form.Duration)
	if duration == "" {
		duration = "15"
	}

	rec.RecipeCategoryID = form.CategoryID
	rec.RecipesTitleEn = form.TitleEn
	rec.RecipesTitleKm = form.TitleKm
	rec.RecipesDescriptionEn = form.DescriptionEn
	rec.RecipesDescriptionKm = form.DescriptionKm
	rec.RecipesImageURL = imageURLs
	rec.RecipesVideoURL = form.VideoURL
	rec.RecipesDuration = duration

	if err := model.Save(r, &rec); err != nil {
		return web.Fail(err)
	}

	if err := syncChildren(r, rec.ID, form.IngredientsJSON, form.StepsJSON); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Recipe updated successfully.")

	return web.RedirectRoute("admin.recipes.index")
}

func Destroy(r *web.Request) *web.Response {
	rec, err := model.FromRoute[models.Recipe](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &rec); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Recipe deleted.")

	return web.RedirectRoute("admin.recipes.index")
}

func resolveImageURLs(r *web.Request, form recipeForm) (string, error) {
	urls := make([]string, 0)
	if form.ImageFile != nil {
		disk := storage.Use("public")
		path, err := form.ImageFile.Store(r, disk, "recipes")
		if err != nil {
			return "", err
		}
		urls = append(urls, "/storage/"+path)
	}

	for line := range strings.SplitSeq(form.ImageURLsText, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			urls = append(urls, trimmed)
		}
	}

	encoded, err := json.Marshal(urls)
	if err != nil {
		return "[]", err
	}

	return string(encoded), nil
}

func syncChildren(r *web.Request, recipeID int64, ingredientsJSON, stepsJSON string) error {
	if _, err := model.Query[models.Ingredient]().WhereEq("recipe_id", recipeID).Delete(r); err != nil {
		return err
	}
	if _, err := model.Query[models.CookingStep]().WhereEq("recipe_id", recipeID).Delete(r); err != nil {
		return err
	}

	if strings.TrimSpace(ingredientsJSON) != "" {
		var items []ingredientInput
		if err := json.Unmarshal([]byte(ingredientsJSON), &items); err == nil {
			for _, item := range items {
				if strings.TrimSpace(item.NameEn) == "" && strings.TrimSpace(item.NameKm) == "" {
					continue
				}
				ing := models.Ingredient{
					RecipeID:            recipeID,
					IngredientsNameEn:   strings.TrimSpace(item.NameEn),
					IngredientsNameKm:   strings.TrimSpace(item.NameKm),
					IngredientsQuantity: strings.TrimSpace(item.Quantity),
					IngredientsUnitEn:   strings.TrimSpace(item.UnitEn),
					IngredientsUnitKm:   strings.TrimSpace(item.UnitKm),
					IngredientsImageURL: strings.TrimSpace(item.ImageURL),
				}
				if err := model.Create(r, &ing); err != nil {
					return err
				}
			}
		}
	}

	if strings.TrimSpace(stepsJSON) != "" {
		var steps []stepInput
		if err := json.Unmarshal([]byte(stepsJSON), &steps); err == nil {
			for idx, step := range steps {
				if strings.TrimSpace(step.InstructionEn) == "" && strings.TrimSpace(step.InstructionKm) == "" {
					continue
				}
				stepNum := step.StepNumber
				if stepNum <= 0 {
					stepNum = int64(idx + 1)
				}
				cs := models.CookingStep{
					RecipeID:             recipeID,
					StepsNumber:          stepNum,
					CookingInstructionEn: strings.TrimSpace(step.InstructionEn),
					CookingInstructionKm: strings.TrimSpace(step.InstructionKm),
				}
				if err := model.Create(r, &cs); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
