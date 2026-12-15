package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Juuwe/data-migration-backend/internal/ds"
	"github.com/Juuwe/data-migration-backend/migrations"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostgresRepository struct {
	db *gorm.DB
}

func New(dsn string) (*PostgresRepository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	if err := migrations.Apply(context.Background(), db); err != nil {
		return nil, fmt.Errorf("apply indexes migration: %w", err)
	}
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Close() error {
	db, err := r.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}

func (r *PostgresRepository) FindMigrationMethodByID(ctx context.Context, migrationMethodID int64) (ds.MigrationMethod, error) {
	var method ds.MigrationMethod

	err := r.db.WithContext(ctx).First(&method, migrationMethodID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
		}
		return ds.MigrationMethod{}, fmt.Errorf("db error: %w", err)
	}

	return method, nil
}

func (r *PostgresRepository) FindNextPublishedMigrationMethodAfterID(ctx context.Context, migrationMethodID int64) (ds.MigrationMethod, error) {
	var method ds.MigrationMethod

	err := r.db.WithContext(ctx).
		Where("id > ? AND status = ?", migrationMethodID, ds.StatusPublished).
		Order("id ASC").
		First(&method).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
		}
		return ds.MigrationMethod{}, fmt.Errorf("db error: %w", err)
	}

	return method, nil
}

func (r *PostgresRepository) FindMigrationMethodDraft(ctx context.Context, creatorID int64) (ds.MigrationMethod, error) {
	var method ds.MigrationMethod

	err := r.db.WithContext(ctx).
		Where("creator_id = ? AND status = ?", creatorID, ds.StatusDraft).
		First(&method).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
		}
		return ds.MigrationMethod{}, fmt.Errorf("db error: %w", err)
	}

	return method, nil
}

func (r *PostgresRepository) FindPublishedMigrationMethods(ctx context.Context) ([]ds.MigrationMethod, error) {
	var methods []ds.MigrationMethod

	err := r.db.WithContext(ctx).
		Where("status = ?", ds.StatusPublished).
		Order("id ASC").
		Find(&methods).Error

	if err != nil {
		return nil, fmt.Errorf("db error: %w", err)
	}
	return methods, nil
}

func (r *PostgresRepository) FindPublishedMigrationMethodsByTime(ctx context.Context, ltime, rtime float64) ([]ds.MigrationMethod, error) {
	var methods []ds.MigrationMethod

	err := r.db.WithContext(ctx).
		Where("status = ? AND time_in_gb BETWEEN ? AND ?", ds.StatusPublished, ltime, rtime).
		Order("id ASC").
		Find(&methods).Error

	if err != nil {
		return nil, fmt.Errorf("db error: %w", err)
	}
	return methods, nil
}

func (r *PostgresRepository) FindPublishedMigrationMethodsPage(ctx context.Context, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	var (
		methods []ds.MigrationMethod
		total   int64
	)

	countQuery := r.db.WithContext(ctx).
		Model(&ds.MigrationMethod{}).
		Where("status = ?", ds.StatusPublished)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count published migration methods: %w", err)
	}

	if limit <= 0 {
		return make([]ds.MigrationMethod, 0), total, nil
	}
	if offset < 0 {
		offset = 0
	}

	err := r.db.WithContext(ctx).
		Where("status = ?", ds.StatusPublished).
		Order("time_in_gb ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&methods).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find published migration methods: %w", err)
	}
	return methods, total, nil
}

func (r *PostgresRepository) FindPublishedMigrationMethodsByTimePage(ctx context.Context, ltime, rtime float64, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	var (
		methods []ds.MigrationMethod
		total   int64
	)

	countQuery := r.db.WithContext(ctx).
		Model(&ds.MigrationMethod{}).
		Where("status = ? AND time_in_gb BETWEEN ? AND ?", ds.StatusPublished, ltime, rtime)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count published migration methods by time: %w", err)
	}

	if limit <= 0 {
		return make([]ds.MigrationMethod, 0), total, nil
	}
	if offset < 0 {
		offset = 0
	}

	err := r.db.WithContext(ctx).
		Where("status = ? AND time_in_gb BETWEEN ? AND ?", ds.StatusPublished, ltime, rtime).
		Order("time_in_gb ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&methods).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find published migration methods by time: %w", err)
	}
	return methods, total, nil
}

func (r *PostgresRepository) FindRandomPublishedMigrationMethodIDs(ctx context.Context, limit int) ([]int64, error) {
	if limit <= 0 {
		return make([]int64, 0), nil
	}

	var ids []int64
	err := r.db.WithContext(ctx).
		Model(&ds.MigrationMethod{}).
		Where("status = ?", ds.StatusPublished).
		Order("RANDOM()").
		Limit(limit).
		Pluck("id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("find random published migration methods: %w", err)
	}
	return ids, nil
}

func (r *PostgresRepository) CountMethodLikesByID(ctx context.Context, methodID int64) (int, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&ds.MigrationMethodLike{}).
		Where("method_id = ?", methodID).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("db error counting likes: %w", err)
	}

	return int(count), nil
}

func (r *PostgresRepository) IsMigrationMethodLiked(ctx context.Context, methodID, userID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&ds.MigrationMethodLike{}).
		Where("method_id = ? AND user_id = ?", methodID, userID).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("check migration method like: %w", err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CountLikesByMethodIDs(ctx context.Context, methodIDs []int64) (map[int64]int, error) {
	if len(methodIDs) == 0 {
		return make(map[int64]int), nil
	}

	var res []struct {
		MethodID int64
		Count    int
	}

	err := r.db.WithContext(ctx).
		Model(&ds.MigrationMethodLike{}).
		Select("method_id, COUNT(*) AS count").
		Where("method_id IN ?", methodIDs).
		Group("method_id").
		Scan(&res).Error

	if err != nil {
		return nil, err
	}

	likesMap := make(map[int64]int, len(res))
	for i := range res {
		likesMap[res[i].MethodID] = res[i].Count
	}

	return likesMap, nil
}

func (r *PostgresRepository) Create(ctx context.Context, migrationMethod *ds.MigrationMethod) error {
	if err := r.db.WithContext(ctx).Create(migrationMethod).Error; err != nil {
		return fmt.Errorf("create migration method: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Update(ctx context.Context, migrationMethod *ds.MigrationMethod) error {
	migrationMethodOperation := r.db.WithContext(ctx).Model(migrationMethod).Where("status = ?", ds.StatusDraft).Updates(map[string]any{
		"description":  migrationMethod.Description,
		"time_in_gb":   migrationMethod.TimeInGb,
		"reliability":  migrationMethod.Reliability,
		"status":       migrationMethod.Status,
		"published_at": migrationMethod.PublishedAt,
	})
	if migrationMethodOperation.Error != nil {
		return fmt.Errorf("update migration method: %w", migrationMethodOperation.Error)
	}
	if migrationMethodOperation.RowsAffected == 0 {
		return ds.ErrMigrationMethodNotFound
	}
	return nil
}

func (r *PostgresRepository) SoftDelete(ctx context.Context, migrationMethodID, creatorID int64) error {
	migrationMethodOperation := r.db.WithContext(ctx).Model(&ds.MigrationMethod{}).
		Where("id = ? AND creator_id = ? AND status IN ?", migrationMethodID, creatorID, []ds.Status{ds.StatusDraft, ds.StatusPublished}).
		Update("status", ds.StatusDeleted)
	if migrationMethodOperation.Error != nil {
		return fmt.Errorf("delete migration method: %w", migrationMethodOperation.Error)
	}
	if migrationMethodOperation.RowsAffected == 0 {
		return ds.ErrMigrationMethodNotFound
	}
	return nil
}

func (r *PostgresRepository) SetMigrationMethodLike(ctx context.Context, methodID, userID int64, like int) error {
	if like == 1 {
		entry := ds.MigrationMethodLike{MethodID: methodID, UserID: userID}
		if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&entry).Error; err != nil {
			return fmt.Errorf("like migration method: %w", err)
		}
		return nil
	}

	if err := r.db.WithContext(ctx).
		Where("method_id = ? AND user_id = ?", methodID, userID).
		Delete(&ds.MigrationMethodLike{}).Error; err != nil {
		return fmt.Errorf("unlike migration method: %w", err)
	}
	return nil
}
