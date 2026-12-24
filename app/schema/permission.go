package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Permission struct{ ent.Schema }

func (Permission) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.String("key").Unique().Immutable(),
		field.Bool("is_active").Default(true),
	}
}

func (Permission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("grants", RolePermission.Type),
	}
}
