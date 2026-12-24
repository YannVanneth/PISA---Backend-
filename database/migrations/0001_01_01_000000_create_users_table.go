package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("first_name").Default("")
		table.String("last_name").Default("")
		table.String("email").Unique()
		table.String("phone_number").Nullable()
		table.String("image_url").Nullable()
		table.Integer("is_verified").Default(0)
		table.String("otp_code").Nullable()
		table.Timestamp("otp_code_expire_at").Nullable()
		table.String("api_token").Nullable().Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
