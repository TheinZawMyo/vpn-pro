package actions

import (
	"context"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

func RecordAudit(ctx context.Context, actorID *int64, action, resourceType string, resourceID int64, reason, details string) error {
	entry := models.AuditLog{
		ActorUserID: actorID, Action: action, ResourceType: resourceType,
		ResourceID: resourceID, Reason: reason, Details: details, CreatedAt: date.Now(ctx),
	}
	return model.Create(ctx, &entry)
}
