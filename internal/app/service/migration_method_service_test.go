package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/Juuwe/data-migration-backend/internal/ds"
)

type objectStoreStub struct {
	keys    []string
	deleted []string
}

func (s *objectStoreStub) Put(_ context.Context, key string, body io.ReadSeeker, size int64, contentType string) error {
	if size <= 0 || contentType == "" {
		return errors.New("invalid upload")
	}
	s.keys = append(s.keys, key)
	return nil
}

func (s *objectStoreStub) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}

func (s *objectStoreStub) PublicURL(key string) string {
	return "http://localhost:9000/data-migration-service/" + key
}

func mediaInputs() (MediaInput, MediaInput) {
	image := []byte("\x89PNG\r\n\x1a\n")
	video := []byte("\x1a\x45\xdf\xa3")
	return MediaInput{Reader: bytes.NewReader(image), Size: int64(len(image))},
		MediaInput{Reader: bytes.NewReader(video), Size: int64(len(video))}
}

type repositoryStub struct {
	draft              ds.MigrationMethod
	draftErr           error
	method             ds.MigrationMethod
	methodErr          error
	published          []ds.MigrationMethod
	publishedErr       error
	created            *ds.MigrationMethod
	updated            *ds.MigrationMethod
	deleteID           int64
	deleteCreatorID    int64
	likeMethodID       int64
	likeUserID         int64
	likeValue          int
	likeCalls          int
	likesCount         int
	likesCountErr      error
	likesMapErr        error
	isLiked            bool
	createErr          error
	updateErr          error
	softDeleteErr      error
	findDraftCreatorID int64
}

func (r *repositoryStub) FindMigrationMethodByID(context.Context, int64) (ds.MigrationMethod, error) {
	return r.method, r.methodErr
}

func (r *repositoryStub) FindNextPublishedMigrationMethodAfterID(_ context.Context, id int64) (ds.MigrationMethod, error) {
	if id == 0 && len(r.published) > 0 {
		return r.published[0], nil
	}
	return r.method, r.methodErr
}

func (r *repositoryStub) FindMigrationMethodDraft(_ context.Context, creatorID int64) (ds.MigrationMethod, error) {
	r.findDraftCreatorID = creatorID
	return r.draft, r.draftErr
}

func (r *repositoryStub) FindPublishedMigrationMethodsByTime(context.Context, float64, float64) ([]ds.MigrationMethod, error) {
	return nil, nil
}

func (r *repositoryStub) FindPublishedMigrationMethods(context.Context) ([]ds.MigrationMethod, error) {
	return r.published, r.publishedErr
}

func (r *repositoryStub) FindPublishedMigrationMethodsPage(_ context.Context, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	if r.publishedErr != nil {
		return nil, 0, r.publishedErr
	}
	return pageMethods(r.published, limit, offset), int64(len(r.published)), nil
}

func (r *repositoryStub) FindPublishedMigrationMethodsByTimePage(_ context.Context, _ float64, _ float64, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	if r.publishedErr != nil {
		return nil, 0, r.publishedErr
	}
	return pageMethods(r.published, limit, offset), int64(len(r.published)), nil
}

func (r *repositoryStub) FindRandomPublishedMigrationMethodIDs(context.Context, int) ([]int64, error) {
	ids := make([]int64, len(r.published))
	for i, method := range r.published {
		ids[i] = method.ID
	}
	return ids, nil
}

func pageMethods(methods []ds.MigrationMethod, limit, offset int) []ds.MigrationMethod {
	if offset >= len(methods) {
		return []ds.MigrationMethod{}
	}
	end := offset + limit
	if end > len(methods) {
		end = len(methods)
	}
	return methods[offset:end]
}

func (r *repositoryStub) CountMethodLikesByID(context.Context, int64) (int, error) {
	return r.likesCount, r.likesCountErr
}

func (r *repositoryStub) CountLikesByMethodIDs(context.Context, []int64) (map[int64]int, error) {
	return map[int64]int{}, r.likesMapErr
}

func (r *repositoryStub) IsMigrationMethodLiked(context.Context, int64, int64) (bool, error) {
	return r.isLiked, nil
}

func (r *repositoryStub) Create(_ context.Context, method *ds.MigrationMethod) error {
	if r.createErr == nil {
		method.ID = 7
	}
	copy := *method
	r.created = &copy
	return r.createErr
}

func (r *repositoryStub) Update(_ context.Context, method *ds.MigrationMethod) error {
	copy := *method
	r.updated = &copy
	return r.updateErr
}

func (r *repositoryStub) SoftDelete(_ context.Context, id, creatorID int64) error {
	r.deleteID = id
	r.deleteCreatorID = creatorID
	return r.softDeleteErr
}

func (r *repositoryStub) SetMigrationMethodLike(_ context.Context, methodID, userID int64, like int) error {
	r.likeMethodID = methodID
	r.likeUserID = userID
	r.likeValue = like
	r.likeCalls++
	if like == 1 && !r.isLiked {
		r.likesCount++
	} else if like == 0 && r.isLiked {
		r.likesCount--
	}
	r.isLiked = like == 1
	return nil
}

func TestGetDraftReturnsMissingDraftWithoutError(t *testing.T) {
	repo := &repositoryStub{draftErr: ds.ErrMigrationMethodNotFound}
	svc := NewMigrationMethodService(repo)

	_, exists, err := svc.GetMigrationMethodDraft(context.Background(), 3)

	if err != nil {
		t.Fatalf("GetMigrationMethodDraft() error = %v", err)
	}
	if exists {
		t.Fatal("GetMigrationMethodDraft() exists = true, want false")
	}
	if repo.findDraftCreatorID != 3 {
		t.Fatalf("FindMigrationMethodDraft() creator ID = %d, want 3", repo.findDraftCreatorID)
	}
}

func TestGetDraftPropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("database is unavailable")
	repo := &repositoryStub{draftErr: wantErr}
	svc := NewMigrationMethodService(repo)

	_, _, err := svc.GetMigrationMethodDraft(context.Background(), 1)

	if !errors.Is(err, wantErr) {
		t.Fatalf("GetMigrationMethodDraft() error = %v, want %v", err, wantErr)
	}
}

func TestGetByIDUsesDefaultMedia(t *testing.T) {
	repo := &repositoryStub{method: ds.MigrationMethod{ID: 7, Status: ds.StatusPublished}}
	svc := NewMigrationMethodService(repo)

	view, err := svc.GetMigrationMethodByID(context.Background(), 7, 1)

	if err != nil {
		t.Fatalf("GetMigrationMethodByID() error = %v", err)
	}
	if view.ImageURL != DefaultImageURL {
		t.Errorf("ImageURL = %q, want %q", view.ImageURL, DefaultImageURL)
	}
	if view.VideoURL != DefaultVideoURL {
		t.Errorf("VideoURL = %q, want %q", view.VideoURL, DefaultVideoURL)
	}
}

func TestGetByIDPropagatesLikesError(t *testing.T) {
	want := errors.New("likes unavailable")
	svc := NewMigrationMethodService(&repositoryStub{
		method: ds.MigrationMethod{ID: 7, Status: ds.StatusPublished}, likesCountErr: want,
	})
	if _, err := svc.GetMigrationMethodByID(context.Background(), 7, 1); !errors.Is(err, want) {
		t.Fatalf("GetMigrationMethodByID() error = %v, want %v", err, want)
	}
}

func TestGetPublishedPropagatesLikesError(t *testing.T) {
	want := errors.New("likes unavailable")
	svc := NewMigrationMethodService(&repositoryStub{
		published: []ds.MigrationMethod{{ID: 7, Status: ds.StatusPublished}}, likesMapErr: want,
	})
	if _, err := svc.GetPublishedMigrationMethods(context.Background(), 1); !errors.Is(err, want) {
		t.Fatalf("GetPublishedMigrationMethods() error = %v, want %v", err, want)
	}
}

func TestGetByIDRejectsDeletedMethod(t *testing.T) {
	repo := &repositoryStub{method: ds.MigrationMethod{ID: 7, Status: ds.StatusDeleted}}
	svc := NewMigrationMethodService(repo)

	_, err := svc.GetMigrationMethodByID(context.Background(), 7, 1)

	if err == nil {
		t.Fatal("GetMigrationMethodByID() error = nil, want deleted method error")
	}
}

func TestGetByIDRejectsDraftMethod(t *testing.T) {
	repo := &repositoryStub{method: ds.MigrationMethod{ID: 7, Status: ds.StatusDraft}}
	svc := NewMigrationMethodService(repo)

	_, err := svc.GetMigrationMethodByID(context.Background(), 7, 1)

	if !errors.Is(err, ds.ErrMigrationMethodNotFound) {
		t.Fatalf("GetMigrationMethodByID() error = %v, want %v", err, ds.ErrMigrationMethodNotFound)
	}
}

func TestGetNextPublishedAfterLastWrapsToFirst(t *testing.T) {
	repo := &repositoryStub{
		methodErr: ds.ErrMigrationMethodNotFound,
		published: []ds.MigrationMethod{{ID: 3, Status: ds.StatusPublished}},
	}
	svc := NewMigrationMethodService(repo)

	view, err := svc.GetNextPublishedMigrationMethodAfterID(context.Background(), 5, 1)

	if err != nil {
		t.Fatalf("GetNextPublishedMigrationMethodAfterID() error = %v", err)
	}
	if view.ID != 3 {
		t.Fatalf("GetNextPublishedMigrationMethodAfterID() ID = %d, want 3", view.ID)
	}
}

func TestPublishDraftRejectsNonFiniteNumbers(t *testing.T) {
	svc := NewMigrationMethodService(&repositoryStub{})
	for _, test := range []struct {
		timeInGb    float64
		reliability float64
		want        error
	}{
		{math.NaN(), 0.5, ErrInvalidTimeInGb},
		{math.Inf(1), 0.5, ErrInvalidTimeInGb},
		{0.5, math.NaN(), ErrInvalidReliability},
	} {
		_, err := svc.PublishMigrationMethodDraft(context.Background(), 1, "описание", test.timeInGb, test.reliability)
		if !errors.Is(err, test.want) {
			t.Fatalf("PublishMigrationMethodDraft(%v, %v) error = %v, want %v", test.timeInGb, test.reliability, err, test.want)
		}
	}
}

func TestGetPublishedBuildsMediaURLsFromKeys(t *testing.T) {
	repo := &repositoryStub{
		published: []ds.MigrationMethod{
			{
				ID:       1,
				Status:   ds.StatusPublished,
				ImageKey: "first.jpg",
				VideoKey: "first.mp4",
			},
			{ID: 2, Status: ds.StatusPublished},
		},
	}
	svc := NewMigrationMethodService(repo, NewMediaService(&objectStoreStub{}))

	views, err := svc.GetPublishedMigrationMethods(context.Background(), 1)

	if err != nil {
		t.Fatalf("GetPublishedMigrationMethods() error = %v", err)
	}
	if views[0].ImageURL != "http://localhost:9000/data-migration-service/first.jpg" || views[0].VideoURL != "http://localhost:9000/data-migration-service/first.mp4" {
		t.Errorf("first view URLs = %q, %q", views[0].ImageURL, views[0].VideoURL)
	}
	if views[1].ImageURL != DefaultImageURL || views[1].VideoURL != DefaultVideoURL {
		t.Errorf("missing media URLs = %q, %q; want defaults", views[1].ImageURL, views[1].VideoURL)
	}
}

func TestCreateDraftMethod(t *testing.T) {
	repo := &repositoryStub{draftErr: ds.ErrMigrationMethodNotFound}
	store := &objectStoreStub{}
	svc := NewMigrationMethodService(repo, NewMediaService(store))
	image, video := mediaInputs()

	view, err := svc.CreateMigrationMethodDraft(context.Background(), "  Быстрая миграция  ", 3, image, video)

	if err != nil {
		t.Fatalf("CreateMigrationMethodDraft() error = %v", err)
	}
	if repo.created == nil {
		t.Fatal("repository Create() was not called")
	}
	if repo.created.Title != "Быстрая миграция" {
		t.Errorf("created title = %q", repo.created.Title)
	}
	if repo.created.Status != ds.StatusDraft || repo.created.CreatorID != 3 {
		t.Errorf("created method = %+v", *repo.created)
	}
	if !strings.HasPrefix(repo.created.ImageKey, "images/") || !strings.HasSuffix(repo.created.ImageKey, ".png") ||
		!strings.HasPrefix(repo.created.VideoKey, "videos/") || !strings.HasSuffix(repo.created.VideoKey, ".webm") || len(store.keys) != 2 {
		t.Errorf("media keys = %q, %q; uploaded = %v", repo.created.ImageKey, repo.created.VideoKey, store.keys)
	}
	if repo.created.Description != nil || repo.created.TimeInGb != nil || repo.created.Reliability != nil || repo.created.PublishedAt != nil {
		t.Errorf("draft fields must be nil: %+v", *repo.created)
	}
	if view.ID != repo.created.ID || view.Title != repo.created.Title ||
		view.Description != nil || view.TimeInGb != nil || view.Reliability != nil ||
		view.ImageURL != store.PublicURL(repo.created.ImageKey) || view.VideoURL != store.PublicURL(repo.created.VideoKey) {
		t.Errorf("created view = %+v", view)
	}
}

func TestCreateDraftMethodRejectsSecondDraft(t *testing.T) {
	repo := &repositoryStub{draft: ds.MigrationMethod{ID: 1, Status: ds.StatusDraft}}
	svc := NewMigrationMethodService(repo)

	image, video := mediaInputs()
	_, err := svc.CreateMigrationMethodDraft(context.Background(), "Еще один", 1, image, video)

	if err == nil {
		t.Fatal("CreateMigrationMethodDraft() error = nil, want duplicate draft error")
	}
	if repo.created != nil {
		t.Fatal("repository Create() was called for a duplicate draft")
	}
}

func TestCreateDraftMethodRequiresMedia(t *testing.T) {
	repo := &repositoryStub{draftErr: ds.ErrMigrationMethodNotFound}
	svc := NewMigrationMethodService(repo, NewMediaService(&objectStoreStub{}))
	image, _ := mediaInputs()
	if _, err := svc.CreateMigrationMethodDraft(context.Background(), "Метод миграции", 1, image, MediaInput{}); !errors.Is(err, ErrInvalidMedia) {
		t.Fatalf("error = %v, want ErrInvalidMedia", err)
	}
	if repo.created != nil {
		t.Fatal("draft was saved without video")
	}
}

func TestCreateDraftMethodCleansUpAfterDatabaseError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	repo := &repositoryStub{draftErr: ds.ErrMigrationMethodNotFound, createErr: wantErr}
	store := &objectStoreStub{}
	svc := NewMigrationMethodService(repo, NewMediaService(store))
	image, video := mediaInputs()
	if _, err := svc.CreateMigrationMethodDraft(context.Background(), "Метод миграции", 1, image, video); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want database error", err)
	}
	if len(store.keys) != 2 || len(store.deleted) != 2 || store.deleted[0] != store.keys[0] || store.deleted[1] != store.keys[1] {
		t.Fatalf("uploaded = %v, deleted = %v", store.keys, store.deleted)
	}
}

func TestPublishDraft(t *testing.T) {
	repo := &repositoryStub{draft: ds.MigrationMethod{ID: 2, Status: ds.StatusDraft}}
	svc := NewMigrationMethodService(repo)

	view, err := svc.PublishMigrationMethodDraft(context.Background(), 3, "  Проверенное описание  ", 0.25, 0.999)

	if err != nil {
		t.Fatalf("PublishMigrationMethodDraft() error = %v", err)
	}
	if repo.updated == nil {
		t.Fatal("repository Update() was not called")
	}
	if repo.updated.Status != ds.StatusPublished {
		t.Errorf("updated status = %q", repo.updated.Status)
	}
	if repo.findDraftCreatorID != 3 {
		t.Errorf("FindMigrationMethodDraft() creator ID = %d, want 3", repo.findDraftCreatorID)
	}
	if repo.updated.Description == nil {
		t.Fatal("updated description is nil")
	}
	if *repo.updated.Description != "Проверенное описание" {
		t.Errorf("updated description = %q", *repo.updated.Description)
	}
	if view.ID != repo.updated.ID || view.Title != repo.updated.Title ||
		view.Description == nil || *view.Description != "Проверенное описание" ||
		view.TimeInGb == nil || *view.TimeInGb != 0.25 ||
		view.Reliability == nil || *view.Reliability != 0.999 {
		t.Errorf("published view = %+v", view)
	}
}

func TestPublishDraftValidatesFields(t *testing.T) {
	tests := []struct {
		name        string
		description string
		timeInGB    float64
		reliability float64
	}{
		{name: "empty description", timeInGB: 0.1, reliability: 0.9},
		{name: "zero time", description: "Описание", reliability: 0.9},
		{name: "reliability above one", description: "Описание", timeInGB: 0.1, reliability: 1.1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repositoryStub{draft: ds.MigrationMethod{ID: 2, Status: ds.StatusDraft}}
			svc := NewMigrationMethodService(repo)

			_, err := svc.PublishMigrationMethodDraft(context.Background(), 1, tt.description, tt.timeInGB, tt.reliability)

			if err == nil {
				t.Fatal("PublishMigrationMethodDraft() error = nil, want validation error")
			}
			if repo.updated != nil {
				t.Fatal("repository Update() was called for invalid fields")
			}
		})
	}
}

func TestDeleteMethodUsesRepositorySQLMethod(t *testing.T) {
	repo := &repositoryStub{}
	svc := NewMigrationMethodService(repo)

	if err := svc.DeleteMigrationMethod(context.Background(), 9, 3); err != nil {
		t.Fatalf("DeleteMigrationMethod() error = %v", err)
	}
	if repo.deleteID != 9 {
		t.Fatalf("SoftDelete() id = %d, want 9", repo.deleteID)
	}
	if repo.deleteCreatorID != 3 {
		t.Fatalf("SoftDelete() creator ID = %d, want 3", repo.deleteCreatorID)
	}
}

func TestSetLikeAllowsOnlyPublishedMethodsAndValidValues(t *testing.T) {
	repo := &repositoryStub{method: ds.MigrationMethod{ID: 7, Status: ds.StatusPublished}, likesCount: 2}
	svc := NewMigrationMethodService(repo)

	for _, test := range []struct {
		value int
		liked bool
		count int
	}{
		{1, true, 3},
		{1, true, 3},
		{0, false, 2},
	} {
		view, err := svc.SetMigrationMethodLike(context.Background(), 7, 3, test.value)
		if err != nil {
			t.Fatalf("SetMigrationMethodLike(%d) error = %v", test.value, err)
		}
		if view.ID != 7 || view.IsMigrationMethodLiked != test.liked || view.LikesCount != test.count {
			t.Fatalf("SetMigrationMethodLike(%d) view = %+v", test.value, view)
		}
		if repo.likeMethodID != 7 || repo.likeUserID != 3 || repo.likeValue != test.value {
			t.Fatalf("SetMigrationMethodLike(%d) delegated method=%d user=%d value=%d", test.value, repo.likeMethodID, repo.likeUserID, repo.likeValue)
		}
	}
	if repo.likeCalls != 3 {
		t.Fatalf("SetMigrationMethodLike() calls = %d, want 3", repo.likeCalls)
	}

	if _, err := svc.SetMigrationMethodLike(context.Background(), 7, 3, 2); !errors.Is(err, ErrInvalidLike) {
		t.Fatalf("SetMigrationMethodLike(2) error = %v, want invalid like", err)
	}
	repo.method.Status = ds.StatusDeleted
	if _, err := svc.SetMigrationMethodLike(context.Background(), 7, 3, 1); !errors.Is(err, ds.ErrMigrationMethodNotFound) {
		t.Fatalf("SetMigrationMethodLike(deleted) error = %v, want not found", err)
	}
	if repo.likeCalls != 3 {
		t.Fatalf("SetMigrationMethodLike() calls after invalid requests = %d, want 3", repo.likeCalls)
	}
}
