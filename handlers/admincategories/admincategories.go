package admincategories

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type categoryForm struct {
	NameEn   string  `json:"name_en"`
	NameKm   string  `json:"name_km"`
	ImageURL *string `json:"image_url"`
}

func (f *categoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NameEn, rule.Required, rule.Max(150)),
		rule.Field(&f.NameKm, rule.Max(150)),
		rule.Field(&f.ImageURL, rule.Max(500)),
	)
}

type categoryItem struct {
	ID          int64   `json:"id"`
	NameEn      string  `json:"name_en"`
	NameKm      string  `json:"name_km"`
	ImageURL    *string `json:"image_url"`
	RecipeCount int     `json:"recipe_count"`
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.RecipeCategory]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recipes, err := model.Query[models.Recipe]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts := make(map[int64]int, len(categories))
	for _, rec := range recipes {
		counts[rec.RecipeCategoryID]++
	}

	items := make([]categoryItem, 0, len(categories))
	for _, cat := range categories {
		items = append(items, categoryItem{
			ID:          cat.ID,
			NameEn:      cat.RecipeCategoriesEn,
			NameKm:      cat.RecipeCategoriesKm,
			ImageURL:    cat.ImageURL,
			RecipeCount: counts[cat.ID],
		})
	}

	return inertia.Render("Admin/Categories/Index", inertia.Props{
		"categories": items,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	cat := models.RecipeCategory{
		RecipeCategoriesEn: form.NameEn,
		RecipeCategoriesKm: form.NameKm,
		ImageURL:           form.ImageURL,
	}
	if err := model.Create(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category created.")

	return web.RedirectRoute("admin.categories.index")
}

func Update(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.RecipeCategory](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[categoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	cat.RecipeCategoriesEn = form.NameEn
	cat.RecipeCategoriesKm = form.NameKm
	cat.ImageURL = form.ImageURL
	if err := model.Save(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category updated.")

	return web.RedirectRoute("admin.categories.index")
}

func Destroy(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.RecipeCategory](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &cat); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Category deleted.")

	return web.RedirectRoute("admin.categories.index")
}
