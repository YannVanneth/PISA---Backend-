package actions

import (
	"context"
	"fmt"
	"math"

	"go.laravel.com/model"

	"app/models"
)

type RatingSummary struct {
	Average float64
	Count   int
}

func RecipeRatingSummaries(ctx context.Context, recipeIDs []int64) (map[int64]RatingSummary, error) {
	summaries := make(map[int64]RatingSummary, len(recipeIDs))
	if len(recipeIDs) == 0 {
		return summaries, nil
	}

	ratings, err := model.Query[models.Rating]().
		WhereIn("recipe_id", recipeIDs).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading recipe ratings: %w", err)
	}

	totals := make(map[int64]int64, len(recipeIDs))
	counts := make(map[int64]int, len(recipeIDs))
	for _, rating := range ratings {
		totals[rating.RecipeID] += rating.RatingValue
		counts[rating.RecipeID]++
	}

	for id, count := range counts {
		avg := float64(totals[id]) / float64(count)
		summaries[id] = RatingSummary{
			Average: math.Round(avg*100) / 100,
			Count:   count,
		}
	}

	return summaries, nil
}
