package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Juuwe/data-migration-backend/internal/app/service"
	"github.com/Juuwe/data-migration-backend/internal/auth"
	"github.com/Juuwe/data-migration-backend/internal/ds"
	"github.com/gin-gonic/gin"
)

type feedRepositoryStub struct {
	service.MigrationMethodRepository
}

func newTestRouter() *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(auth.WithUserID(c.Request.Context(), 1))
		c.Next()
	})
	return router
}

func (feedRepositoryStub) FindMigrationMethodByID(context.Context, int64) (ds.MigrationMethod, error) {
	return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
}

func TestGetFeedItemNotFoundReturnsEmpty404(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := service.NewMigrationMethodService(feedRepositoryStub{})
	router := newTestRouter()
	router.GET("/api/methods/feed", NewMigrationMethodHandler(svc).GetMigrationMethodFeedItem)

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/methods/feed?id=999", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusNotFound)
	}
	if response.Body.Len() != 0 {
		t.Fatalf("response body = %q, want empty", response.Body.String())
	}
}

type jsonRepositoryStub struct {
	service.MigrationMethodRepository
	draft             ds.MigrationMethod
	published         []ds.MigrationMethod
	likedMethodIDs    map[int64]bool
	checkedLikeUserID int64
	created           *ds.MigrationMethod
	updated           *ds.MigrationMethod
	deletedID         int64
	nextID            int64
	likeID            int64
	likeUser          int64
	likeValue         int
	likeCalls         int
	likesCount        int
	isLiked           bool
}

type objectStoreStub struct{}

func (objectStoreStub) Put(context.Context, string, io.ReadSeeker, int64, string) error { return nil }
func (objectStoreStub) Delete(context.Context, string) error                            { return nil }
func (objectStoreStub) PublicURL(key string) string {
	return "http://localhost:9000/data-migration-service/" + key
}

func multipartDraftRequest(t *testing.T) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("title", "Новый метод миграции"); err != nil {
		t.Fatal(err)
	}
	for _, file := range []struct {
		name string
		mediaData []byte
	}{
		{"image", []byte("\x89PNG\r\n\x1a\n")},
		{"video", []byte("\x1a\x45\xdf\xa3")},
	} {
		part, err := writer.CreateFormFile(file.name, file.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(file.mediaData); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/methods", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func (r *jsonRepositoryStub) FindPublishedMigrationMethods(context.Context) ([]ds.MigrationMethod, error) {
	return r.published, nil
}

func (r *jsonRepositoryStub) FindPublishedMigrationMethodsPage(_ context.Context, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	return pageSlice(r.published, limit, offset), int64(len(r.published)), nil
}

func (r *jsonRepositoryStub) FindPublishedMigrationMethodsByTimePage(_ context.Context, _ float64, _ float64, limit, offset int) ([]ds.MigrationMethod, int64, error) {
	return pageSlice(r.published, limit, offset), int64(len(r.published)), nil
}

func (r *jsonRepositoryStub) FindRandomPublishedMigrationMethodIDs(context.Context, int) ([]int64, error) {
	ids := make([]int64, len(r.published))
	for i, method := range r.published {
		ids[i] = method.ID
	}
	return ids, nil
}

func pageSlice(methods []ds.MigrationMethod, limit, offset int) []ds.MigrationMethod {
	if offset >= len(methods) {
		return []ds.MigrationMethod{}
	}
	end := offset + limit
	if end > len(methods) {
		end = len(methods)
	}
	return methods[offset:end]
}

func (r *jsonRepositoryStub) FindMigrationMethodByID(_ context.Context, id int64) (ds.MigrationMethod, error) {
	for _, method := range r.published {
		if method.ID == id {
			return method, nil
		}
	}
	return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
}

func (r *jsonRepositoryStub) FindNextPublishedMigrationMethodAfterID(_ context.Context, id int64) (ds.MigrationMethod, error) {
	r.nextID = id
	for _, method := range r.published {
		if method.ID > id {
			return method, nil
		}
	}
	return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
}

func (r *jsonRepositoryStub) CountMethodLikesByID(context.Context, int64) (int, error) {
	return r.likesCount, nil
}

func (r *jsonRepositoryStub) IsMigrationMethodLiked(_ context.Context, methodID, userID int64) (bool, error) {
	r.checkedLikeUserID = userID
	return r.likedMethodIDs[methodID], nil
}

func (r *jsonRepositoryStub) CountLikesByMethodIDs(context.Context, []int64) (map[int64]int, error) {
	return map[int64]int{}, nil
}

func (r *jsonRepositoryStub) FindMigrationMethodDraft(context.Context, int64) (ds.MigrationMethod, error) {
	if r.draft.ID == 0 {
		return ds.MigrationMethod{}, ds.ErrMigrationMethodNotFound
	}
	return r.draft, nil
}

func (r *jsonRepositoryStub) Create(_ context.Context, method *ds.MigrationMethod) error {
	method.ID = 7
	created := *method
	r.created = &created
	r.draft = created
	return nil
}

func (r *jsonRepositoryStub) Update(_ context.Context, method *ds.MigrationMethod) error {
	updated := *method
	r.updated = &updated
	return nil
}

func (r *jsonRepositoryStub) SoftDelete(_ context.Context, id, creatorID int64) error {
	r.deletedID = id
	if creatorID != int64(1) {
		return errors.New("unexpected creator ID")
	}
	return nil
}

func (r *jsonRepositoryStub) SetMigrationMethodLike(_ context.Context, methodID, userID int64, like int) error {
	r.likeID = methodID
	r.likeUser = userID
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

func TestDraftWorkflowUsesStatusCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{}
	handler := NewMigrationMethodHandler(service.NewMigrationMethodService(repo, service.NewMediaService(objectStoreStub{})))
	router := newTestRouter()
	router.GET("/api/v1/methods/draft", handler.GetMigrationMethodDraft)
	router.POST("/api/v1/methods", handler.CreateMigrationMethodDraft)
	router.PUT("/api/v1/methods/publish", handler.PublishMigrationMethodDraft)
	router.DELETE("/api/v1/methods/:id", handler.SoftDeleteMigrationMethod)

	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{http.MethodGet, "/api/v1/methods/draft", "", http.StatusNotFound},
		{http.MethodPut, "/api/v1/methods/publish", `{"description":"Описание","time_in_gb":0.25,"reliability":0.9}`, http.StatusNotFound},
		{http.MethodPost, "/api/v1/methods", "", http.StatusCreated},
		{http.MethodGet, "/api/v1/methods/draft", "", http.StatusOK},
		{http.MethodPut, "/api/v1/methods/publish", `{"description":"Описание","time_in_gb":0.25,"reliability":0.9}`, http.StatusOK},
		{http.MethodDelete, "/api/v1/methods/7", "", http.StatusNoContent},
	}

	var createdBody []byte
	for _, test := range tests {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		if test.method == http.MethodPost {
			request = multipartDraftRequest(t)
		}
		if test.body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("%s %s: status = %d, want %d; body = %q", test.method, test.path, response.Code, test.status, response.Body.String())
		}
		if test.method == http.MethodPost && test.status == http.StatusCreated {
			if response.Header().Get("Location") != "/api/v1/methods/draft" || !json.Valid(response.Body.Bytes()) {
				t.Fatalf("POST draft: Location = %q, body = %q", response.Header().Get("Location"), response.Body.String())
			}
			var body map[string]map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body["draft"]["id"] != float64(7) {
				t.Fatalf("POST draft: created object = %q, error = %v", response.Body.String(), err)
			}
			createdBody = append([]byte(nil), response.Body.Bytes()...)
		} else if test.method == http.MethodGet && test.status == http.StatusOK {
			if !json.Valid(response.Body.Bytes()) {
				t.Fatalf("GET draft: invalid JSON: %q", response.Body.String())
			}
			if !bytes.Equal(response.Body.Bytes(), createdBody) {
				t.Fatalf("GET draft = %q, POST draft = %q", response.Body.String(), createdBody)
			}
		} else if test.method == http.MethodPut && test.status == http.StatusOK {
			var body map[string]map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("PUT publish: invalid JSON: %q", response.Body.String())
			}
			method := body["method"]
			if len(method) != 10 || method["id"] != float64(7) || method["title"] != "Новый метод миграции" ||
				method["description"] != "Описание" || method["time_in_gb"] != 0.25 || method["reliability"] != 0.9 {
				t.Fatalf("PUT publish: method = %v", method)
			}
		} else if response.Body.Len() != 0 {
			t.Fatalf("%s %s: body = %q, want empty", test.method, test.path, response.Body.String())
		}
	}

	if repo.created == nil || repo.created.Title != "Новый метод миграции" {
		t.Fatalf("created draft = %+v", repo.created)
	}
	if repo.updated == nil || repo.updated.Status != ds.StatusPublished {
		t.Fatalf("published draft = %+v", repo.updated)
	}
	if repo.deletedID != 7 {
		t.Fatalf("deleted ID = %d, want 7", repo.deletedID)
	}
}

func TestCreateDraftRejectsMissingVideo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{}
	handler := NewMigrationMethodHandler(service.NewMigrationMethodService(repo, service.NewMediaService(objectStoreStub{})))
	router := newTestRouter()
	router.POST("/api/v1/methods", handler.CreateMigrationMethodDraft)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("title", "Метод миграции"); err != nil {
		t.Fatal(err)
	}
	image, err := writer.CreateFormFile("image", "photo.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := image.Write([]byte("\x89PNG\r\n\x1a\n")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/methods", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || repo.created != nil {
		t.Fatalf("status = %d, created = %+v, body = %q", response.Code, repo.created, response.Body.String())
	}
}

func TestMethodMutationsRejectSystemFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{}
	handler := NewMigrationMethodHandler(service.NewMigrationMethodService(repo))
	router := newTestRouter()
	router.POST("/api/v1/methods", handler.CreateMigrationMethodDraft)
	router.PUT("/api/v1/methods/publish", handler.PublishMigrationMethodDraft)

	for _, test := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/methods", `{"title":"Метод миграции","status":"published"}`},
		{http.MethodPost, "/api/v1/methods", `{"title":"Метод миграции","image_url":"/photo.png","video_url":"/video.mp4"}`},
		{http.MethodPut, "/api/v1/methods/publish", `{"description":"Описание","time_in_gb":0.25,"reliability":0.9,"creator_id":77}`},
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		router.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest || response.Body.Len() != 0 {
			t.Fatalf("%s %s: status = %d, body = %q", test.method, test.path, response.Code, response.Body.String())
		}
	}
	if repo.created != nil || repo.updated != nil {
		t.Fatalf("repository was called for system fields: created = %+v, updated = %+v", repo.created, repo.updated)
	}
}

func TestMethodRoutesReadIDsFromQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{published: []ds.MigrationMethod{
		{ID: 3, Title: "Первая", Status: ds.StatusPublished},
		{ID: 7, Title: "Вторая", Status: ds.StatusPublished},
	}, likedMethodIDs: map[int64]bool{7: true}}
	handler := NewMigrationMethodHandler(service.NewMigrationMethodService(repo))
	router := newTestRouter()
	router.GET("/api/methods", handler.GetMigrationMethodsGrid)
	router.GET("/api/methods/feed", handler.GetMigrationMethodFeedItem)

	tests := []struct {
		path      string
		field     string
		wantID    float64
		wantLiked bool
	}{
		{"/api/methods", "methods", 3, false},
		{"/api/methods/feed", "method", 3, false},
		{"/api/methods/feed?id=7", "method", 7, true},
		{"/api/methods/feed?id=3&next=true", "method", 7, true},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, body = %q", test.path, response.Code, response.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", test.path, err)
		}
		var method map[string]any
		if test.field == "methods" {
			method = body[test.field].([]any)[0].(map[string]any)
		} else {
			method = body[test.field].(map[string]any)
		}
		if method["id"] != test.wantID {
			t.Fatalf("GET %s: id = %v, want %v", test.path, method["id"], test.wantID)
		}
		if test.field == "method" && method["is_liked"] != test.wantLiked {
			t.Fatalf("GET %s: is_liked = %v, want %v", test.path, method["is_liked"], test.wantLiked)
		}
		if test.field == "methods" {
			if _, exists := method["is_liked"]; exists {
				t.Fatalf("GET %s: is_liked should only be in the feed", test.path)
			}
		}
		for _, field := range []string{"status", "creator_id", "created_at", "published_at"} {
			if _, exists := method[field]; exists {
				t.Fatalf("GET %s: %s was exposed in JSON", test.path, field)
			}
		}
	}
	if repo.nextID != 3 {
		t.Fatalf("next lookup ID = %d, want 3", repo.nextID)
	}
	if repo.checkedLikeUserID != int64(1) {
		t.Fatalf("like lookup user ID = %d, want %d", repo.checkedLikeUserID, int64(1))
	}
}

func TestGetFeedItemRejectsInvalidQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newTestRouter()
	router.GET("/api/methods/feed", NewMigrationMethodHandler(service.NewMigrationMethodService(feedRepositoryStub{})).GetMigrationMethodFeedItem)

	for _, path := range []string{
		"/api/methods/feed?id=",
		"/api/methods/feed?id=abc",
		"/api/methods/feed?id=0",
		"/api/methods/feed?next=true",
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Fatalf("GET %s: status = %d, want 400", path, response.Code)
		}
	}
}

func TestGetGridRejectsNonFiniteFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{}
	router := newTestRouter()
	router.GET("/api/methods", NewMigrationMethodHandler(service.NewMigrationMethodService(repo)).GetMigrationMethodsGrid)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/methods?min_time=NaN&max_time=1", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	var body struct {
		MinTime float64 `json:"min_time"`
		MaxTime float64 `json:"max_time"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.MinTime != 0.01 || body.MaxTime != 1 {
		t.Fatalf("filter = %v..%v, want 0.01..1", body.MinTime, body.MaxTime)
	}
}

func TestDraftAndPublishedMethodsShareCommonJSONFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	description := "Готовое описание"
	timeInGb := 0.25
	reliability := 0.9
	repo := &jsonRepositoryStub{
		draft: ds.MigrationMethod{ID: 1, Title: "Черновик", Status: ds.StatusDraft},
		published: []ds.MigrationMethod{{
			ID: 2, Title: "Метод миграции", Status: ds.StatusPublished,
			Description: &description, TimeInGb: &timeInGb, Reliability: &reliability,
		}},
	}
	handler := NewMigrationMethodHandler(service.NewMigrationMethodService(repo))
	router := newTestRouter()
	router.GET("/api/methods/draft", handler.GetMigrationMethodDraft)
	router.GET("/api/methods/feed", handler.GetMigrationMethodFeedItem)

	fields := []string{
		"id", "title", "description", "description_en", "image_url", "video_url",
		"created_by_current_user", "likes_count", "time_in_gb", "reliability",
	}
	for _, test := range []struct {
		path            string
		key             string
		wantDescription any
		wantTime        any
		wantReliability any
	}{
		{"/api/methods/draft", "draft", nil, nil, nil},
		{"/api/methods/feed", "method", description, timeInGb, reliability},
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d", test.path, response.Code)
		}
		var body map[string]map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", test.path, err)
		}
		method := body[test.key]
		wantFieldCount := len(fields)
		if test.key == "method" {
			wantFieldCount++
			if method["is_liked"] != false {
				t.Fatalf("GET %s: is_liked = %v, want false", test.path, method["is_liked"])
			}
		}
		if len(method) != wantFieldCount {
			t.Fatalf("GET %s: fields = %v", test.path, method)
		}
		for _, field := range fields {
			if _, exists := method[field]; !exists {
				t.Fatalf("GET %s: missing %s", test.path, field)
			}
		}
		if method["description"] != test.wantDescription || method["time_in_gb"] != test.wantTime || method["reliability"] != test.wantReliability {
			t.Fatalf("GET %s: optional fields = %v", test.path, method)
		}
	}
}

func TestSetLikeUsesCurrentUserAndAcceptsOnlyZeroOrOne(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &jsonRepositoryStub{published: []ds.MigrationMethod{{ID: 7, Status: ds.StatusPublished}}, likesCount: 2}
	router := newTestRouter()
	router.POST("/api/v1/methods/:id/like", NewMigrationMethodHandler(service.NewMigrationMethodService(repo)).SetMigrationMethodLike)

	for _, test := range []struct {
		path   string
		body   string
		status int
		value  int
		liked  bool
		count  float64
	}{
		{"/api/v1/methods/7/like", `{"like":1}`, http.StatusOK, 1, true, 3},
		{"/api/v1/methods/7/like", `{"like":1}`, http.StatusOK, 1, true, 3},
		{"/api/v1/methods/7/like", `{"like":0}`, http.StatusOK, 0, false, 2},
		{"/api/v1/methods/7/like", `{"like":2}`, http.StatusBadRequest, 0, false, 0},
		{"/api/v1/methods/7/like", `{"like":1,"status":"published"}`, http.StatusBadRequest, 0, false, 0},
		{"/api/v1/methods/7/like", `{}`, http.StatusBadRequest, 0, false, 0},
		{"/api/v1/methods/bad/like", `{"like":1}`, http.StatusBadRequest, 0, false, 0},
		{"/api/v1/methods/8/like", `{"like":1}`, http.StatusNotFound, 0, false, 0},
	} {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("POST %s %s: status = %d, body = %q", test.path, test.body, response.Code, response.Body.String())
		}
		if test.status == http.StatusOK {
			var body map[string]map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatalf("POST %s %s: invalid JSON: %q", test.path, test.body, response.Body.String())
			}
			method := body["method"]
			if len(body) != 1 || len(method) != 3 || method["id"] != float64(7) ||
				method["is_liked"] != test.liked || method["likes_count"] != test.count {
				t.Fatalf("POST %s %s: method = %v", test.path, test.body, method)
			}
			if repo.likeID != 7 || repo.likeUser != int64(1) || repo.likeValue != test.value {
				t.Fatalf("like delegation = method %d, user %d, value %d", repo.likeID, repo.likeUser, repo.likeValue)
			}
		} else if response.Body.Len() != 0 {
			t.Fatalf("POST %s %s: error body = %q", test.path, test.body, response.Body.String())
		}
	}
	if repo.likeCalls != 3 {
		t.Fatalf("SetMigrationMethodLike repository calls = %d, want 3", repo.likeCalls)
	}
}
