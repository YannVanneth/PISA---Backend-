package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPisaTables(ctx context.Context) error {
	if err := schema.Create(ctx, "recipe_categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("recipe_categories_en")
		table.String("recipe_categories_km").Default("")
		table.String("image_url").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "recipes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_category_id").Constrained().CascadeOnDelete()
		table.String("recipes_title_en")
		table.String("recipes_title_km").Default("")
		table.Text("recipes_description_en").Default("")
		table.Text("recipes_description_km").Default("")
		table.Text("recipes_image_url").Default("[]")
		table.String("recipes_video_url").Default("")
		table.Integer("recipes_view_counts").Default(0)
		table.String("recipes_duration").Default("15")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ingredients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.String("ingredients_name_en")
		table.String("ingredients_name_km").Default("")
		table.String("ingredients_quantity").Default("")
		table.String("ingredients_unit_en").Default("")
		table.String("ingredients_unit_km").Default("")
		table.String("ingredients_image_url").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cooking_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.Integer("steps_number")
		table.Text("cooking_instruction_en")
		table.Text("cooking_instruction_km").Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("parent_comment_id").Nullable()
		table.Integer("react_count").Default(0)
		table.Text("contents")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "comment_reactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("comment_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Boolean("is_liked").Default(false)
		table.Timestamps()
		table.Unique("comment_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ratings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("rating_value")
		table.Timestamps()
		table.Unique("recipe_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("recipe_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("favorite_status").Default(1)
		table.Timestamps()
		table.Unique("recipe_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("message")
		table.String("date").Default("")
		table.String("time").Default("")
		table.Integer("is_read").Default(0)
		table.String("type").Default("announcement")
		table.Timestamps()
	})
}
