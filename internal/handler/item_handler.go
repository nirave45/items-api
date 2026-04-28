package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nischitha/items-api/internal/domain"
	"github.com/nischitha/items-api/internal/service"
)

// ItemHandler holds the HTTP handlers for the /items resource.
type ItemHandler struct {
	svc service.ItemService
}

// NewItemHandler returns a new ItemHandler.
func NewItemHandler(svc service.ItemService) *ItemHandler {
	return &ItemHandler{svc: svc}
}

// RegisterRoutes attaches all item routes to the given router group.
func (h *ItemHandler) RegisterRoutes(rg *gin.RouterGroup) {
	items := rg.Group("/items")
	{
		items.GET("", h.GetAll)
		items.GET("/:id", h.GetByID)
		items.POST("", h.Create)
		items.PUT("/:id", h.Update)
		items.DELETE("/:id", h.Delete)
	}
}

// GetAll godoc
// @Summary      List all items
// @Description  Returns all items from the inventory
// @Tags         items
// @Produce      json
// @Success      200  {array}   domain.Item
// @Failure      500  {object}  ErrorResponse
// @Router       /items [get]
func (h *ItemHandler) GetAll(c *gin.Context) {
	items, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("failed to fetch items"))
		return
	}
	c.JSON(http.StatusOK, items)
}

// GetByID godoc
// @Summary      Get item by ID
// @Description  Returns a single item by its UUID
// @Tags         items
// @Produce      json
// @Param        id   path      string  true  "Item ID (UUID)"
// @Success      200  {object}  domain.Item
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /items/{id} [get]
func (h *ItemHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse("item not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse("failed to fetch item"))
		return
	}
	c.JSON(http.StatusOK, item)
}

// Create godoc
// @Summary      Create a new item
// @Description  Adds a new item to the inventory
// @Tags         items
// @Accept       json
// @Produce      json
// @Param        item  body      domain.CreateItemRequest  true  "Item payload"
// @Success      201   {object}  domain.Item
// @Failure      400   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /items [post]
func (h *ItemHandler) Create(c *gin.Context) {
	var req domain.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err.Error()))
		return
	}
	item, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse("failed to create item"))
		return
	}
	c.JSON(http.StatusCreated, item)
}

// Update godoc
// @Summary      Update an item
// @Description  Updates an existing item by ID
// @Tags         items
// @Accept       json
// @Produce      json
// @Param        id    path      string                    true  "Item ID (UUID)"
// @Param        item  body      domain.UpdateItemRequest  true  "Update payload"
// @Success      200   {object}  domain.Item
// @Failure      400   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /items/{id} [put]
func (h *ItemHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req domain.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err.Error()))
		return
	}
	item, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse("item not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse("failed to update item"))
		return
	}
	c.JSON(http.StatusOK, item)
}

// Delete godoc
// @Summary      Delete an item
// @Description  Removes an item from the inventory by ID
// @Tags         items
// @Param        id   path  string  true  "Item ID (UUID)"
// @Success      204
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /items/{id} [delete]
func (h *ItemHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.svc.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse("item not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse("failed to delete item"))
		return
	}
	c.Status(http.StatusNoContent)
}

// ErrorResponse is the standard error envelope.
type ErrorResponse struct {
	Error string `json:"error"`
}

func errorResponse(msg string) ErrorResponse {
	return ErrorResponse{Error: msg}
}
