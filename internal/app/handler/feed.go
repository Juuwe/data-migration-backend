package handler

import (
	"net/http"
	"strconv"

	"github.com/Juuwe/data-migration-backend/internal/app/service"
	"github.com/gin-gonic/gin"
)

type FeedHandler struct {
	service *service.MigrationMethodService
}

type FeedPageData struct {
	Method service.MigrationMethodView
}

func NewFeedHandler(s *service.MigrationMethodService) *FeedHandler {
	return &FeedHandler{service: s}
}

func (h *FeedHandler) Feed(c *gin.Context) {
	idStr := c.Query("id")
	nextStr := c.Query("next")
	ctx := c.Request.Context()

	var (
		method service.MigrationMethodView
		err    error
	)

	if idStr == "" {
		var published []service.MigrationMethodView
		published, err = h.service.GetPublishedMigrationMethods(ctx)
		if err != nil || len(published) == 0 {
			c.HTML(http.StatusNotFound, "feed.html", NewPageContext("Ошибка", "feed", false, FeedPageData{}))
			return
		}
		method = published[0]
	} else {
		var id int
		id, err = strconv.Atoi(idStr)
		if err != nil {
			c.HTML(http.StatusBadRequest, "feed.html", NewPageContext("Ошибка ID", "feed", false, FeedPageData{}))
			return
		}

		if nextStr == "true" {
			method, err = h.service.GetNextPublishedMigrationMethodAfterID(ctx, id)
		} else {
			method, err = h.service.GetMigrationMethodByID(ctx, id)
		}

		if err != nil {
			c.HTML(http.StatusNotFound, "feed.html", NewPageContext("Не найдено", "feed", false, FeedPageData{}))
			return
		}
	}

	page := NewPageContext("Лента", "feed", false, FeedPageData{Method: method})
	c.HTML(http.StatusOK, "feed", page)
}
