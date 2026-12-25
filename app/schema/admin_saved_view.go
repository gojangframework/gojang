package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	"time"
)

// AdminSavedView stores private workspace query preferences.
type AdminSavedView struct{ ent.Schema }

func (AdminSavedView) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("user_id", uuid.UUID{}).Immutable(),
		field.String("resource").NotEmpty().Immutable(),
		field.String("name").NotEmpty().MaxLen(100),
		field.Text("config"),
		field.Int("version").Default(1),
		field.Bool("is_default").Default(false),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (AdminSavedView) Edges() []ent.Edge {
	return []ent.Edge{edge.From("user", User.Type).Ref("admin_saved_views").Field("user_id").Unique().Required().Immutable()}
}
func (AdminSavedView) Indexes() []ent.Index {
	return []ent.Index{index.Fields("user_id", "resource", "name").Unique(), index.Fields("user_id", "resource").Unique().StorageKey("adminsavedview_single_default").Annotations(entsql.IndexWhere("is_default"))}
}
