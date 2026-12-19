package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// TaskAttachment stores metadata for files uploaded to a task.
// Actual file bytes are stored on disk under UUID storage_key, never exposed publicly.
type TaskAttachment struct {
	ent.Schema
}

func (TaskAttachment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("tenant_id", uuid.UUID{}),
		field.UUID("task_id", uuid.UUID{}),
		field.UUID("uploaded_by_id", uuid.UUID{}),
		field.String("original_name").NotEmpty().MaxLen(255),
		field.String("storage_key").NotEmpty().MaxLen(255).Unique(),
		field.String("mime_type").NotEmpty().MaxLen(120),
		field.Int64("size_bytes").Positive(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (TaskAttachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),
		edge.From("uploaded_by", User.Type).Ref("attachments").Field("uploaded_by_id").Unique().Required(),
	}
}

func (TaskAttachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "task_id"),
	}
}
