package service

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Juuwe/data-migration-backend/internal/ds"
)

const (
	DefaultImageURL   = "/static/images/default.svg"
	DefaultVideoURL   = "/static/videos/default.mp4"
	mediaCheckTimeout = 2 * time.Second
)

var mediaHTTPClient = &http.Client{Timeout: mediaCheckTimeout}

type MigrationMethodRepository interface {
	FindMigrationMethodByID(ctx context.Context, id int64) (ds.MigrationMethod, error)
	FindNextPublishedMigrationMethodAfterID(ctx context.Context, id int64) (ds.MigrationMethod, error)
	FindMigrationMethodDraft(ctx context.Context, creatorID int64) (ds.MigrationMethod, error)
	FindPublishedMigrationMethodsByTime(ctx context.Context, ltime, rtime float64) ([]ds.MigrationMethod, error)
	FindPublishedMigrationMethods(ctx context.Context) ([]ds.MigrationMethod, error)

	CountMethodLikesByID(ctx context.Context, methodID int64) (int, error)
	CountLikesByMethodIDs(ctx context.Context, methodIDs []int64) (map[int64]int, error)

	Create(ctx context.Context, method *ds.MigrationMethod) error
	Update(ctx context.Context, method *ds.MigrationMethod) error
	SoftDeleteSQL(ctx context.Context, id int64) error
}

type MigrationMethodService struct {
	repo              MigrationMethodRepository
	mediaURLAvailable func(context.Context, string) bool
}

func NewMigrationMethodService(repo MigrationMethodRepository) *MigrationMethodService {
	return &MigrationMethodService{
		repo:              repo,
		mediaURLAvailable: isMediaURLAvailable,
	}
}

type MigrationMethodView struct {
	ds.MigrationMethod
	LikesCount  int
	TimeInGb    float64
	Reliability float64
}

func isMediaURLAvailable(ctx context.Context, rawURL string) bool {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	// Локальные SSR-файлы проверяются самим HTTP-сервером приложения.
	if parsedURL.Scheme == "" {
		return strings.HasPrefix(parsedURL.Path, "/")
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return false
	}
	response, err := mediaHTTPClient.Do(req)
	if err != nil {
		return false
	}
	defer response.Body.Close()

	return response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusBadRequest
}

func (s *MigrationMethodService) resolveMediaURL(ctx context.Context, rawURL, fallbackURL string) string {
	if strings.TrimSpace(rawURL) == "" || !s.mediaURLAvailable(ctx, rawURL) {
		return fallbackURL
	}
	return rawURL
}

func (s *MigrationMethodService) buildView(ctx context.Context, m ds.MigrationMethod, likesCount int) MigrationMethodView {
	m.VideoURL = s.resolveMediaURL(ctx, m.VideoURL, DefaultVideoURL)
	m.ImageURL = s.resolveMediaURL(ctx, m.ImageURL, DefaultImageURL)

	view := MigrationMethodView{
		MigrationMethod: m,
		LikesCount:      likesCount,
	}
	if m.TimeInGb != nil {
		view.TimeInGb = *m.TimeInGb
	}
	if m.Reliability != nil {
		view.Reliability = *m.Reliability
	}
	return view
}

func (s *MigrationMethodService) buildSingleView(ctx context.Context, m *ds.MigrationMethod) (MigrationMethodView, error) {
	likesCount, err := s.repo.CountMethodLikesByID(ctx, m.ID)
	if err != nil {
		log.Printf("[WARN] Failed to get likes count for method %d: %v", m.ID, err)
	}

	return s.buildView(ctx, *m, likesCount), nil
}

func (s *MigrationMethodService) buildViewList(ctx context.Context, methods []ds.MigrationMethod) ([]MigrationMethodView, error) {
	if len(methods) == 0 {
		return make([]MigrationMethodView, 0), nil
	}

	methodIDs := make([]int64, len(methods))
	for i := range methods {
		methodIDs[i] = methods[i].ID
	}

	likesMap, err := s.repo.CountLikesByMethodIDs(ctx, methodIDs)
	if err != nil {
		log.Printf("Failed to fetch likes count batch: %v", err)
	}

	views := make([]MigrationMethodView, len(methods))
	for i := range methods {
		id := methods[i].ID
		views[i] = s.buildView(ctx, methods[i], likesMap[id])
	}

	return views, nil
}

func (s *MigrationMethodService) GetMigrationMethodDraft(ctx context.Context, creatorID int64) (MigrationMethodView, bool, error) {
	draft, err := s.repo.FindMigrationMethodDraft(ctx, creatorID)
	if err != nil {
		if errors.Is(err, ds.ErrMigrationMethodNotFound) {
			return MigrationMethodView{}, false, nil
		}
		return MigrationMethodView{}, false, err
	}
	return s.buildView(ctx, draft, 0), true, nil
}

func (s *MigrationMethodService) GetPublishedMigrationMethods(ctx context.Context) ([]MigrationMethodView, error) {
	methods, err := s.repo.FindPublishedMigrationMethods(ctx)
	if err != nil {
		return nil, err
	}

	return s.buildViewList(ctx, methods)
}

func (s *MigrationMethodService) GetNextPublishedMigrationMethodAfterID(ctx context.Context, id int64) (MigrationMethodView, error) {
	m, err := s.repo.FindNextPublishedMigrationMethodAfterID(ctx, id)
	if err != nil {
		if !errors.Is(err, ds.ErrMigrationMethodNotFound) {
			return MigrationMethodView{}, err
		}

		published, findErr := s.repo.FindPublishedMigrationMethods(ctx)
		if findErr != nil {
			return MigrationMethodView{}, findErr
		}
		if len(published) == 0 {
			return MigrationMethodView{}, ds.ErrMigrationMethodNotFound
		}
		m = published[0]
	}

	return s.buildSingleView(ctx, &m)
}

func (s *MigrationMethodService) GetMigrationMethodByID(ctx context.Context, id int64) (MigrationMethodView, error) {
	m, err := s.repo.FindMigrationMethodByID(ctx, id)
	if err != nil {
		return MigrationMethodView{}, err
	}

	if !m.IsPublished() {
		return MigrationMethodView{}, ds.ErrMigrationMethodNotFound
	}

	return s.buildSingleView(ctx, &m)
}

func (s *MigrationMethodService) GetPublishedMigrationMethodsByTime(ctx context.Context, minTime, maxTime float64) ([]MigrationMethodView, error) {
	methods, err := s.repo.FindPublishedMigrationMethodsByTime(ctx, minTime, maxTime)
	if err != nil {
		return []MigrationMethodView{}, err
	}

	return s.buildViewList(ctx, methods)
}

func (s *MigrationMethodService) CreateMigrationMethodDraft(ctx context.Context, title string, creatorID int64) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("название не может быть пустым")
	}
	if len([]rune(title)) > 255 {
		return errors.New("название не может быть длиннее 255 символов")
	}

	_, exists, err := s.GetMigrationMethodDraft(ctx, creatorID)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("черновик уже существует")
	}

	m := ds.MigrationMethod{
		Title:     title,
		Status:    ds.StatusDraft,
		CreatorID: creatorID,
	}
	return s.repo.Create(ctx, &m)
}

func (s *MigrationMethodService) PublishMigrationMethodDraft(ctx context.Context, creatorID int64, desc string, timeInGb, reliability float64) error {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return errors.New("описание не может быть пустым")
	}
	if timeInGb <= 0 {
		return errors.New("время на Гб должно быть больше нуля")
	}
	if reliability < 0 || reliability > 1 {
		return errors.New("коэффициент надежности должен быть от 0 до 1")
	}

	draft, err := s.repo.FindMigrationMethodDraft(ctx, creatorID)
	if err != nil {
		if errors.Is(err, ds.ErrMigrationMethodNotFound) {
			return errors.New("черновик не найден")
		}
		return err
	}

	draft.Description = &desc
	draft.TimeInGb = &timeInGb
	draft.Reliability = &reliability
	draft.Status = ds.StatusPublished
	publishedAt := time.Now()
	draft.PublishedAt = &publishedAt

	return s.repo.Update(ctx, &draft)
}

func (s *MigrationMethodService) DeleteMigrationMethod(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("некорректный ID")
	}
	return s.repo.SoftDeleteSQL(ctx, id)
}
