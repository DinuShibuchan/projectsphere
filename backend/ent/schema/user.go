package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// User represents a platform administrator or tenant-scoped user.
// Email is globally unique so the single login form resolves tenant and role server-side.
type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("tenant_id", uuid.UUID{}).Optional().Nillable(),
		field.String("full_name").NotEmpty().MaxLen(120),
		field.String("email").NotEmpty().MaxLen(180).Unique(),
		field.String("password_hash").NotEmpty().Sensitive(),
		field.Enum("role").Values("SUPER_ADMIN", "ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER"),
		field.Bool("is_active").Default(true),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("users").Field("tenant_id").Unique(),
		edge.To("managed_projects", Project.Type),
		edge.To("project_memberships", ProjectMember.Type),
		edge.To("assigned_tasks", Task.Type),
		edge.To("created_tasks", Task.Type),
		edge.To("comments", TaskComment.Type),
		edge.To("attachments", TaskAttachment.Type),
		edge.To("notifications", Notification.Type),
		edge.To("audit_logs", AuditLog.Type),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "role"),
		index.Fields("tenant_id", "is_active"),
	}
}
