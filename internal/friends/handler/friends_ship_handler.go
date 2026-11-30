package handler

import (
	"net/http"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/pkg/response"

	"github.com/gin-gonic/gin"
)

type FriendshipHandler struct {
	service domain.FriendshipService
}

func NewFriendshipHandler(service domain.FriendshipService) *FriendshipHandler {
	return &FriendshipHandler{service: service}
}

func (h *FriendshipHandler) List(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	friendships, err := h.service.List(c.Request.Context(), userID)
	if err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, toFriendListResponse(friendships, userID))
}

func (h *FriendshipHandler) Delete(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	friendID := c.Param("friendId")
	if friendID == "" {
		c.JSON(http.StatusBadRequest, response.Error{Message: "invalid friend id", Code: "INVALID_FRIEND_ID"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), userID, friendID); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}
