package service

import (
	"context"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/google/uuid"
)

// RecordAuditTx writes an immutable audit log entry inside an existing transaction.
func RecordAuditTx(
	ctx context.Context,
	tx *ent.Tx,
	tenantID *uuid.UUID,
	actorID *uuid.UUID,
	action, entityType string,
	entityID *uuid.UUID,
	metadata map[string]any,
) error {
	builder := tx.AuditLog.Create().
		SetAction(action).
		SetEntityType(entityType)
	if tenantID != nil {
		builder.SetTenantID(*tenantID)
	}
	if actorID != nil {
		builder.SetActorID(*actorID)
	}
	if entityID != nil {
		builder.SetEntityID(*entityID)
	}
	if metadata != nil {
		builder.SetMetadata(metadata)
	}
	_, err := builder.Save(ctx)
	return err
}

// RecordAudit writes an immutable audit log entry using the standard Ent client.
func RecordAudit(
	ctx context.Context,
	client *ent.Client,
	tenantID *uuid.UUID,
	actorID *uuid.UUID,
	action, entityType string,
	entityID *uuid.UUID,
	metadata map[string]any,
) error {
	builder := client.AuditLog.Create().
		SetAction(action).
		SetEntityType(entityType)
	if tenantID != nil {
		builder.SetTenantID(*tenantID)
	}
	if actorID != nil {
		builder.SetActorID(*actorID)
	}
	if entityID != nil {
		builder.SetEntityID(*entityID)
	}
	if metadata != nil {
		builder.SetMetadata(metadata)
	}
	_, err := builder.Save(ctx)
	return err
}

// CreateNotificationTx inserts an in-app notification inside an existing transaction.
func CreateNotificationTx(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, userID uuid.UUID,
	title, message, notifType string,
	entityID *uuid.UUID,
) error {
	builder := tx.Notification.Create().
		SetTenantID(tenantID).
		SetUserID(userID).
		SetTitle(title).
		SetMessage(message).
		SetType(notifType)
	if entityID != nil {
		builder.SetEntityID(*entityID)
	}
	_, err := builder.Save(ctx)
	return err
}
