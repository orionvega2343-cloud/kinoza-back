package handler

import (
	"net/http"
	"strconv"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/internal/friends/dto"
	"kinoza-back/pkg/response"

	"github.com/gin-gonic/gin"
)

type FriendRequestHandler struct {
	service domain.FriendRequestService
}

func NewFriendRequestHandler(service domain.FriendRequestService) *FriendRequestHandler {
	return &FriendRequestHandler{
		service: service,
	}
}

func getUserID(c *gin.Context) (string, bool) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Error{Message: "unauthorized", Code: "UNAUTHORIZED"})
		return "", false
	}
	return userID, true
}

func getRequestID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, response.Error{Message: "invalid request id", Code: "INVALID_REQUEST_ID"})
		return 0, false
	}
	return id, true
}

func (h *FriendRequestHandler) Send(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var body dto.SendFriendRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, response.Error{Message: err.Error(), Code: "FAILED_TO_BIND"})
		return
	}

	req := &domain.FriendRequest{
		FromUserID: userID,
		ToUserID:   body.ToUserID,
	}

	if err := h.service.Send(c.Request.Context(), req); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusCreated, toFriendRequestResponse(req))
}

func (h *FriendRequestHandler) Accept(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	requestID, ok := getRequestID(c)
	if !ok {
		return
	}

	if err := h.service.Accept(c.Request.Context(), requestID, userID); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func (h *FriendRequestHandler) Decline(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	requestID, ok := getRequestID(c)
	if !ok {
		return
	}

	if err := h.service.Decline(c.Request.Context(), requestID, userID); err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func (h *FriendRequestHandler) ListIncoming(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	requests, err := h.service.ListIncoming(c.Request.Context(), userID)
	if err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, toFriendRequestListResponse(requests))
}

func (h *FriendRequestHandler) ListOutgoing(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	requests, err := h.service.ListOutgoing(c.Request.Context(), userID)
	if err != nil {
		status, resp := mapServiceError(err)
		c.JSON(status, resp)
		return
	}

	c.JSON(http.StatusOK, toFriendRequestListResponse(requests))
}
