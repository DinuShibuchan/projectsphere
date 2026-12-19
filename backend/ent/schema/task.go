package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Task represents a unit of work inside a tenant project.
type Task struct {
	ent.Schema
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("tenant_id", uuid.UUID{}),
		field.UUID("project_id", uuid.UUID{}),
		field.String("title").NotEmpty().MaxLen(200),
		field.Text("description").Optional(),
		field.Enum("status").Values("TODO", "IN_PROGRESS", "IN_REVIEW", "DONE").Default("TODO"),
		field.Enum("priority").Values("LOW", "MEDIUM", "HIGH", "CRITICAL").Default("MEDIUM"),
		field.Time("due_date").Optional().Nillable(),
		field.UUID("assignee_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("created_by_id", uuid.UUID{}),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("tasks").Field("tenant_id").Unique().Required(),
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required(),
		edge.From("assignee", User.Type).Ref("assigned_tasks").Field("assignee_id").Unique(),
		edge.From("created_by", User.Type).Ref("created_tasks").Field("created_by_id").Unique().Required(),
		edge.To("comments", TaskComment.Type),
		edge.To("attachments", TaskAttachment.Type),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "project_id"),
		index.Fields("tenant_id", "assignee_id", "status"),
	}
}
