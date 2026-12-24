package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type RolePermission struct{ ent.Schema }

func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("role_id", uuid.UUID{}),
		field.UUID("permission_id", uuid.UUID{}),
		field.Time("created_at").Default(time.Now),
	}
}

func (RolePermission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("role", Role.Type).Ref("grants").Field("role_id").Unique().Required(),
		edge.From("permission", Permission.Type).Ref("grants").Field("permission_id").Unique().Required(),
	}
}

func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{index.Fields("role_id", "permission_id").Unique()}
}
