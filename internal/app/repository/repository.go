package repository

import (
	"context"
	"github.com/Juuwe/data-migration-backend/internal/app/model"
)

type MigrationMethodRepository interface {
	FindMigrationMethodByID(ctx context.Context, ID int) (model.MigrationMethod, error)
	FindNextPublishedMigrationMethodAfterID(ctx context.Context, ID int) (model.MigrationMethod, error)
	FindMigrationMethodDraft(ctx context.Context) (model.MigrationMethod, error)
	FindPublishedMigrationMethodsByTime(ctx context.Context, ltime, rtime float64) ([]model.MigrationMethod, error)
	FindPublishedMigrationMethods(ctx context.Context) ([]model.MigrationMethod, error)
}
