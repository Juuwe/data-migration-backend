package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/Juuwe/data-migration-backend/internal/app/serializer"
	"github.com/Juuwe/data-migration-backend/internal/ds"
)

const (
	DefaultImageURL = "/static/images/default.svg"
	DefaultVideoURL = "/static/videos/default.mp4"
)

var (
	ErrDraftTitleRequired = errors.New("название не может быть пустым")
	ErrDraftTitleTooLong  = errors.New("название не может быть длиннее 255 символов")
	ErrDraftAlreadyExists = errors.New("черновик уже существует")
	ErrInvalidDescription = errors.New("описание не может быть пустым")
	ErrInvalidTimeInGb    = errors.New("время на Гб должно быть больше нуля")
	ErrInvalidReliability = errors.New("коэффициент надежности должен быть от 0 до 1")
)

type MigrationMethodRepository interface {
	FindMigrationMethodByID(ctx context.Context, id int64) (ds.MigrationMethod, error)
	FindNextPublishedMigrationMethodAfterID(ctx context.Context, id int64) (ds.MigrationMethod, error)
	FindMigrationMethodDraft(ctx context.Context, creatorID int64) (ds.MigrationMethod, error)
	FindPublishedMigrationMethodsByTime(ctx context.Context, ltime, rtime float64) ([]ds.MigrationMethod, error)
	FindPublishedMigrationMethods(ctx context.Context) ([]ds.MigrationMethod, error)
	FindPublishedMigrationMethodsPage(ctx context.Context, limit, offset int) ([]ds.MigrationMethod, int64, error)
	FindPublishedMigrationMethodsByTimePage(ctx context.Context, ltime, rtime float64, limit, offset int) ([]ds.MigrationMethod, int64, error)
	FindRandomPublishedMigrationMethodIDs(ctx context.Context, limit int) ([]int64, error)

	CountMethodLikesByID(ctx context.Context, methodID int64) (int, error)
	CountLikesByMethodIDs(ctx context.Context, methodIDs []int64) (map[int64]int, error)
	IsMigrationMethodLiked(ctx context.Context, methodID, userID int64) (bool, error)

	Create(ctx context.Context, method *ds.MigrationMethod) error
	Update(ctx context.Context, method *ds.MigrationMethod) error
	SoftDelete(ctx context.Context, id, creatorID int64) error
	SetMigrationMethodLike(ctx context.Context, methodID, userID int64, like int) error
}

type MigrationMethodService struct {
	repo  MigrationMethodRepository
	media *MediaService
}

func NewMigrationMethodService(repo MigrationMethodRepository, media ...*MediaService) *MigrationMethodService {
	var mediaService *MediaService
	if len(media) > 0 {
		mediaService = media[0]
	}
	return &MigrationMethodService{
		repo:  repo,
		media: mediaService,
	}
}

func (s *MigrationMethodService) serializeMigrationMethod(migrationMethod ds.MigrationMethod, likesCount int, currentUserID int64) serializer.MigrationMethod {
	if s.media == nil {
		return serializer.NewMethod(migrationMethod, likesCount, currentUserID, DefaultImageURL, DefaultVideoURL)
	}
	return serializer.NewMethod(migrationMethod, likesCount, currentUserID,
		s.media.publicURL(migrationMethod.ImageKey, DefaultImageURL),
		s.media.publicURL(migrationMethod.VideoKey, DefaultVideoURL))
}

func (s *MigrationMethodService) serializeSingleMigrationMethod(ctx context.Context, migrationMethod ds.MigrationMethod, currentUserID int64) (serializer.MigrationMethod, error) {
	likesCount, err := s.repo.CountMethodLikesByID(ctx, migrationMethod.ID)
	if err != nil {
		return serializer.MigrationMethod{}, err
	}

	return s.serializeMigrationMethod(migrationMethod, likesCount, currentUserID), nil
}

func (s *MigrationMethodService) serializeMigrationMethodList(ctx context.Context, methods []ds.MigrationMethod, currentUserID int64) ([]serializer.MigrationMethod, error) {
	if len(methods) == 0 {
		return make([]serializer.MigrationMethod, 0), nil
	}

	methodIDs := make([]int64, len(methods))
	for i := range methods {
		methodIDs[i] = methods[i].ID
	}

	likesMap, err := s.repo.CountLikesByMethodIDs(ctx, methodIDs)
	if err != nil {
		return nil, err
	}

	migrationMethodViews := make([]serializer.MigrationMethod, len(methods))
	for i := range methods {
		migrationMethodID := methods[i].ID
		migrationMethodViews[i] = s.serializeMigrationMethod(methods[i], likesMap[migrationMethodID], currentUserID)
	}

	return migrationMethodViews, nil
}

func (s *MigrationMethodService) GetMigrationMethodDraft(ctx context.Context, creatorID int64) (serializer.MigrationMethod, bool, error) {
	draft, err := s.repo.FindMigrationMethodDraft(ctx, creatorID)
	if err != nil {
		if errors.Is(err, ds.ErrMigrationMethodNotFound) {
			return serializer.MigrationMethod{}, false, nil
		}
		return serializer.MigrationMethod{}, false, err
	}
	return s.serializeMigrationMethod(draft, 0, creatorID), true, nil
}

func (s *MigrationMethodService) GetPublishedMigrationMethods(ctx context.Context, currentUserID int64) ([]serializer.MigrationMethod, error) {
	methods, err := s.repo.FindPublishedMigrationMethods(ctx)
	if err != nil {
		return nil, err
	}

	return s.serializeMigrationMethodList(ctx, methods, currentUserID)
}

func (s *MigrationMethodService) GetPublishedMigrationMethodsPage(ctx context.Context, currentUserID int64, limit, offset int) ([]serializer.MigrationMethod, int64, error) {
	methods, total, err := s.repo.FindPublishedMigrationMethodsPage(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	views, err := s.serializeMigrationMethodList(ctx, methods, currentUserID)
	if err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

func (s *MigrationMethodService) GetNextPublishedMigrationMethodAfterID(ctx context.Context, migrationMethodID, currentUserID int64) (serializer.MigrationMethod, error) {
	migrationMethod, err := s.repo.FindNextPublishedMigrationMethodAfterID(ctx, migrationMethodID)
	if err != nil {
		if !errors.Is(err, ds.ErrMigrationMethodNotFound) {
			return serializer.MigrationMethod{}, err
		}
		if migrationMethodID == 0 {
			return serializer.MigrationMethod{}, err
		}

		migrationMethod, err = s.repo.FindNextPublishedMigrationMethodAfterID(ctx, 0)
		if err != nil {
			return serializer.MigrationMethod{}, err
		}
	}

	return s.serializeSingleMigrationMethod(ctx, migrationMethod, currentUserID)
}

func (s *MigrationMethodService) GetMigrationMethodByID(ctx context.Context, migrationMethodID, currentUserID int64) (serializer.MigrationMethod, error) {
	migrationMethod, err := s.repo.FindMigrationMethodByID(ctx, migrationMethodID)
	if err != nil {
		return serializer.MigrationMethod{}, err
	}

	if !migrationMethod.IsPublished() {
		return serializer.MigrationMethod{}, ds.ErrMigrationMethodNotFound
	}

	return s.serializeSingleMigrationMethod(ctx, migrationMethod, currentUserID)
}

func (s *MigrationMethodService) IsMigrationMethodLiked(ctx context.Context, methodID, userID int64) (bool, error) {
	return s.repo.IsMigrationMethodLiked(ctx, methodID, userID)
}

func (s *MigrationMethodService) GetPublishedMigrationMethodsByTime(ctx context.Context, minTime, maxTime float64, currentUserID int64) ([]serializer.MigrationMethod, error) {
	methods, err := s.repo.FindPublishedMigrationMethodsByTime(ctx, minTime, maxTime)
	if err != nil {
		return nil, err
	}

	return s.serializeMigrationMethodList(ctx, methods, currentUserID)
}

func (s *MigrationMethodService) GetPublishedMigrationMethodsByTimePage(ctx context.Context, minTime, maxTime float64, currentUserID int64, limit, offset int) ([]serializer.MigrationMethod, int64, error) {
	methods, total, err := s.repo.FindPublishedMigrationMethodsByTimePage(ctx, minTime, maxTime, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	views, err := s.serializeMigrationMethodList(ctx, methods, currentUserID)
	if err != nil {
		return nil, 0, err
	}
	return views, total, nil
}

func (s *MigrationMethodService) CreateMigrationMethodDraft(ctx context.Context, title string, creatorID int64, imageInput, videoInput MediaInput) (serializer.MigrationMethod, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return serializer.MigrationMethod{}, ErrDraftTitleRequired
	}
	if len([]rune(title)) > 255 {
		return serializer.MigrationMethod{}, ErrDraftTitleTooLong
	}

	_, err := s.repo.FindMigrationMethodDraft(ctx, creatorID)
	if err == nil {
		return serializer.MigrationMethod{}, ErrDraftAlreadyExists
	}
	if !errors.Is(err, ds.ErrMigrationMethodNotFound) {
		return serializer.MigrationMethod{}, err
	}
	if s.media == nil {
		return serializer.MigrationMethod{}, errors.New("хранилище медиа не настроено")
	}

	image, err := s.media.prepareImage(imageInput)
	if err != nil {
		return serializer.MigrationMethod{}, err
	}
	video, err := s.media.prepareVideo(videoInput)
	if err != nil {
		return serializer.MigrationMethod{}, err
	}
	if err := s.media.upload(ctx, image); err != nil {
		return serializer.MigrationMethod{}, errors.Join(err, s.media.cleanup(ctx, image.key))
	}
	if err := s.media.upload(ctx, video); err != nil {
		return serializer.MigrationMethod{}, errors.Join(err, s.media.cleanup(ctx, image.key, video.key))
	}

	migrationMethod := ds.MigrationMethod{
		Title:     title,
		Status:    ds.StatusDraft,
		CreatorID: creatorID,
		ImageKey:  image.key,
		VideoKey:  video.key,
	}
	if err := s.repo.Create(ctx, &migrationMethod); err != nil {
		return serializer.MigrationMethod{}, errors.Join(err, s.media.cleanup(ctx, image.key, video.key))
	}
	return s.serializeMigrationMethod(migrationMethod, 0, creatorID), nil
}

func (s *MigrationMethodService) PublishMigrationMethodDraft(ctx context.Context, creatorID int64, desc string, timeInGb, reliability float64) (serializer.MigrationMethod, error) {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return serializer.MigrationMethod{}, ErrInvalidDescription
	}
	if timeInGb <= 0 || math.IsNaN(timeInGb) || math.IsInf(timeInGb, 0) {
		return serializer.MigrationMethod{}, ErrInvalidTimeInGb
	}
	if reliability < 0 || reliability > 1 || math.IsNaN(reliability) || math.IsInf(reliability, 0) {
		return serializer.MigrationMethod{}, ErrInvalidReliability
	}

	draft, err := s.repo.FindMigrationMethodDraft(ctx, creatorID)
	if err != nil {
		return serializer.MigrationMethod{}, err
	}

	draft.Description = &desc
	draft.TimeInGb = &timeInGb
	draft.Reliability = &reliability
	draft.Status = ds.StatusPublished
	publishedAt := time.Now()
	draft.PublishedAt = &publishedAt

	if err := s.repo.Update(ctx, &draft); err != nil {
		return serializer.MigrationMethod{}, err
	}
	return s.serializeSingleMigrationMethod(ctx, draft, creatorID)
}

func (s *MigrationMethodService) DeleteMigrationMethod(ctx context.Context, migrationMethodID, creatorID int64) error {
	if migrationMethodID <= 0 {
		return errors.New("некорректный ID")
	}
	return s.repo.SoftDelete(ctx, migrationMethodID, creatorID)
}

var ErrInvalidLike = errors.New("значение like должно быть 0 или 1")

func (s *MigrationMethodService) SetMigrationMethodLike(ctx context.Context, methodID, userID int64, like int) (serializer.MigrationMethodLike, error) {
	if methodID <= 0 || userID <= 0 {
		return serializer.MigrationMethodLike{}, errors.New("некорректный ID")
	}
	if like != 0 && like != 1 {
		return serializer.MigrationMethodLike{}, ErrInvalidLike
	}

	method, err := s.repo.FindMigrationMethodByID(ctx, methodID)
	if err != nil {
		return serializer.MigrationMethodLike{}, err
	}
	if !method.IsPublished() {
		return serializer.MigrationMethodLike{}, ds.ErrMigrationMethodNotFound
	}

	if err := s.repo.SetMigrationMethodLike(ctx, methodID, userID, like); err != nil {
		return serializer.MigrationMethodLike{}, err
	}
	likesCount, err := s.repo.CountMethodLikesByID(ctx, methodID)
	if err != nil {
		return serializer.MigrationMethodLike{}, err
	}
	return serializer.NewLike(methodID, like == 1, likesCount), nil
}
