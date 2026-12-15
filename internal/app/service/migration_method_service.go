package service

import (
	"context"
	"errors"
	"log"

	"github.com/Juuwe/data-migration-backend/internal/app/model"
	"github.com/Juuwe/data-migration-backend/internal/app/repository"
)

type MigrationMethodService struct {
	repo    repository.MigrationMethodRepository
	storage *StorageService
}

func NewMigrationMethodService(repo repository.MigrationMethodRepository, storage *StorageService) *MigrationMethodService {
	return &MigrationMethodService{
		repo:    repo,
		storage: storage,
	}
}

type MigrationMethodView struct {
	model.MigrationMethod
	VideoURL   string
	ImageURL   string
	LikesCount int
}

func (s *MigrationMethodService) buildView(ctx context.Context, m model.MigrationMethod) MigrationMethodView {
	videoURL, err := s.storage.GetURL(ctx, m.VideoKey)
	if err != nil {
		log.Printf("[ERROR] Failed to get video URL for key '%s': %v", m.VideoKey, err)
	}

	imageURL, err := s.storage.GetURL(ctx, m.ImageKey)
	if err != nil {
		log.Printf("[ERROR] Failed to get image URL for key '%s': %v", m.ImageKey, err)
	}

	return MigrationMethodView{
		MigrationMethod: m,
		VideoURL:        videoURL,
		ImageURL:        imageURL,
		LikesCount:      len(m.Likes),
	}
}

func (s *MigrationMethodService) GetMigrationMethodDraft(ctx context.Context) (MigrationMethodView, error) {
	draft, err := s.repo.FindMigrationMethodDraft(ctx)
	if err != nil {
		return MigrationMethodView{}, err
	}
	return s.buildView(ctx, draft), nil
}

func (s *MigrationMethodService) GetPublishedMigrationMethods(ctx context.Context) ([]MigrationMethodView, error) {
	methods, err := s.repo.FindPublishedMigrationMethods(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]MigrationMethodView, len(methods))
	for i, m := range methods {
		views[i] = s.buildView(ctx, m)
	}
	return views, nil
}

func (s *MigrationMethodService) GetNextPublishedMigrationMethodAfterID(ctx context.Context, id int) (MigrationMethodView, error) {
	m, err := s.repo.FindNextPublishedMigrationMethodAfterID(ctx, id)
	if err != nil {
		return MigrationMethodView{}, err
	}
	return s.buildView(ctx, m), nil
}

func (s *MigrationMethodService) GetMigrationMethodByID(ctx context.Context, id int) (MigrationMethodView, error) {
	m, err := s.repo.FindMigrationMethodByID(ctx, id)
	if err != nil {
		return MigrationMethodView{}, err
	}

	if m.IsDeleted() {
		return MigrationMethodView{}, errors.New("метод удален")
	}

	return s.buildView(ctx, m), nil
}

func (s *MigrationMethodService) GetPublishedMigrationMethodsByTime(ctx context.Context, minTime, maxTime float64) ([]MigrationMethodView, error) {
	methods, err := s.repo.FindPublishedMigrationMethodsByTime(ctx, minTime, maxTime)
	if err != nil {
		return []MigrationMethodView{}, err
	}

	views := make([]MigrationMethodView, len(methods))
	for i, m := range methods {
		views[i] = s.buildView(ctx, m)
	}
	return views, nil
}
