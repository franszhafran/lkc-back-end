package controller

import (
	"strings"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/service"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/middlewares"
	wshandler "github.com/franszhafran/lkc-back-end/pkg/dashboard/websocket"
)

type DocumentController struct {
	service service.DocumentService
	watcher *wshandler.DocumentWatcher
}

func NewDocumentController(service service.DocumentService, watcher *wshandler.DocumentWatcher) *DocumentController {
	return &DocumentController{
		service: service,
		watcher: watcher,
	}
}

func (ctrl *DocumentController) Route(router fiber.Router) {
	documents := router.Group("/documents", middlewares.JWTAuthMiddleware())

	documents.Post("/", ctrl.CreateDocument)
	documents.Get("/:id", ctrl.GetDocument)
	documents.Delete("/:id", ctrl.DeleteDocument)
	documents.Patch("/:id", ctrl.UpdateDocumentTitle)
	documents.Get("/:id/content", ctrl.DownloadDocument)
	documents.Get("/", ctrl.ListDocuments)
	documents.Get("/:id/status", ctrl.GetDocumentStatus)
	documents.Get("/:id/events", ctrl.GetDocumentEvents)

	// WebSocket endpoint (upgrade middleware will be applied in router)
	documents.Get("/:id/watch", websocket.New(ctrl.WatchDocument))

 	// RECENT LIST removal endpoint
 	recent := router.Group("/recent", middlewares.JWTAuthMiddleware())
 	recent.Delete("/:id", ctrl.RemoveFromRecentList)
}
// RemoveFromRecentList removes a document from the user's RECENT LIST (persistent, not deleting the document itself)
func (ctrl *DocumentController) RemoveFromRecentList(c *fiber.Ctx) error {
 	userID, err := middlewares.GetUserID(c)
 	if err != nil {
 		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
 	}

 	idStr := c.Params("id")
 	docID, err := uuid.Parse(idStr)
 	if err != nil {
 		return middlewares.ErrorHandler(c, commons.BadRequestError)
 	}

 	err = ctrl.service.RemoveFromRecentList(userID, docID)
 	if err != nil {
 		log.Error(err, "Failed to remove document from RECENT LIST")
 		return middlewares.ErrorHandler(c, err)
 	}

 	return c.SendStatus(fiber.StatusNoContent)
}

func (ctrl *DocumentController) CreateDocument(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	// Parse multipart form data
	file, err := c.FormFile("file")
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	// Create document with file
	result, err := ctrl.service.CreateWithFile(file, userID)
	if err != nil {
		log.Error(err, "Failed to create document")
		return middlewares.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (ctrl *DocumentController) UploadPublicDocument(c *fiber.Ctx) error {
	// Parse multipart form data
	file, err := c.FormFile("file")
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	// Create public document with file
	result, err := ctrl.service.CreatePublicDocument(file)
	if err != nil {
		log.Error(err, "Failed to create public document")
		return middlewares.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (ctrl *DocumentController) GetDocument(c *fiber.Ctx) error {
	//authorize user
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.GetForUser(id, userID)
	if err != nil {
		log.Error(err, "Failed to get document")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *DocumentController) DeleteDocument(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if err := ctrl.service.Delete(id, userID); err != nil {
		log.Error(err, "Failed to delete document")
		return middlewares.ErrorHandler(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (ctrl *DocumentController) UpdateDocumentTitle(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	var req dto.UpdateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if req.Title == nil && req.IsPublic == nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if req.Title != nil {
		if title := strings.TrimSpace(*req.Title); title == "" {
			return middlewares.ErrorHandler(c, commons.BadRequestError)
		}
		if err := ctrl.service.UpdateTitle(id, userID, strings.TrimSpace(*req.Title)); err != nil {
			log.Error(err, "Failed to update document title")
			return middlewares.ErrorHandler(c, err)
		}
	}

	if req.IsPublic != nil {
		if err := ctrl.service.SetPublicStatus(id, userID, *req.IsPublic); err != nil {
			log.Error(err, "Failed to update document public status")
			return middlewares.ErrorHandler(c, err)
		}
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (ctrl *DocumentController) DownloadDocument(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	fileResp, err := ctrl.service.Download(id, userID)
	if err != nil {
		log.Error(err, "Failed to download document")
		return middlewares.ErrorHandler(c, err)
	}

	c.Set("Content-Type", fileResp.MimeType)
	c.Set("Content-Disposition", "inline; filename=\""+fileResp.Filename+"\"")

	return c.Send(fileResp.Data)
}

func (ctrl *DocumentController) ListDocuments(c *fiber.Ctx) error {
	userID, err := middlewares.GetUserID(c)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.UnauthorizedError)
	}

	var query dto.ListDocumentsQuery
	if err := c.QueryParser(&query); err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	if query.Scope != "lab" {
		query.CreatedBy = userID.String()
	}

	result, err := ctrl.service.List(&query)
	if err != nil {
		log.Error(err, "Failed to list documents")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(result)
}

func (ctrl *DocumentController) GetDocumentStatus(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	result, err := ctrl.service.GetStatus(id)
	if err != nil {
		log.Error(err, "Failed to get document status")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(fiber.Map{
		"document_id": result.ID,
		"status":      result.Status,
	})
}

func (ctrl *DocumentController) GetDocumentEvents(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return middlewares.ErrorHandler(c, commons.BadRequestError)
	}

	// Parse "since" timestamp from query params
	sinceStr := c.Query("since", "")
	var since time.Time

	hasSinceParam := sinceStr != ""
	if hasSinceParam {
		since, err = time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			// Try Unix timestamp
			sinceUnix := c.QueryInt("since", 0)
			since = time.Unix(int64(sinceUnix), 0)
		}
	} else {
		// Default to last 7 days
		since = time.Now().Add(-7 * 24 * time.Hour)
	}

	events, err := ctrl.service.GetEventsSince(id, since)
	if err != nil {
		log.Error(err, "Failed to get document events")
		return middlewares.ErrorHandler(c, err)
	}

	return c.JSON(fiber.Map{
		"document_id": id,
		"events":      events,
		"has_more":    false,
	})
}

func (ctrl *DocumentController) WatchDocument(c *websocket.Conn) {
	// Get document ID from path params
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.Close()
		return
	}

	// Verify document exists
	_, err = ctrl.service.GetByID(id)
	if err != nil {
		c.Close()
		return
	}

	// Handle WebSocket connection
	ctrl.watcher.HandleConnection(c, id)
}
