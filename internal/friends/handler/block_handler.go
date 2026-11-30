package handler

import (
	"net/http"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/internal/friends/dto"
	"kinoza-back/pkg/response"

	"github.com/gin-gonic/gin"
)

type BlockHandler struct {
	service domain.BlockService
}

func NewBlockHandler(service domain.BlockService) *BlockHandler {
	return &BlockHandler{service: service}
}

func (h *BlockHandler) Create(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var body dto.BlockRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.Error{Message: err.Error(), Code: "FAILED_TO_BIND"})
		return
	}

	if err := h.service.Block(c.Request.Context(), userID, body.BlockedUserID); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusCreated, gin.H{})
}

func (h *BlockHandler) Unblock(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var body dto.BlockRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.Error{Message: err.Error(), Code: "FAILED_TO_BIND"})
		return
	}

	if err := h.service.Unblock(c.Request.Context(), userID, body.BlockedUserID); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func (h *BlockHandler) List(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	blocks, err := h.service.List(c.Request.Context(), userID)
	if err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, toBlockListResponse(blocks, userID))
}
