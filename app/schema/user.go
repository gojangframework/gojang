package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("email").
			Unique().
			NotEmpty(),
		field.String("password_hash").
			Sensitive(),
		field.Bool("is_active").
			Default(true),
		field.Bool("is_staff").
			Default(false),
		field.Bool("is_superuser").
			Default(false),
		field.Bool("is_email_verified").
			Default(false),
		field.String("email_verification_token").
			Optional().
			Nillable().
			Sensitive(),
		field.Time("email_verification_expiry").
			Optional().
			Nillable(),
		field.String("password_reset_token").
			Optional().
			Nillable().
			Sensitive(),
		field.Time("password_reset_expiry").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
		field.Time("last_login").
			Optional().
			Nillable(),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.To("role_assignments", UserRole.Type),
		edge.To("admin_saved_views", AdminSavedView.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email"),
		index.Fields("email_verification_token").
			Unique(),
		index.Fields("password_reset_token").
			Unique(),
	}
}
