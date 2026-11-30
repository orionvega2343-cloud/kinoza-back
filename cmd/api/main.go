package main

import (
	"fmt"
	"log/slog"
	"time"

	"kinoza-back/internal/auth/handler"
	"kinoza-back/internal/auth/repository"
	"kinoza-back/internal/auth/service"
	friendsHandler "kinoza-back/internal/friends/handler"
	friendsRepository "kinoza-back/internal/friends/repository"
	friendsService "kinoza-back/internal/friends/service"
	historyHandler "kinoza-back/internal/history/handler"
	historyRepository "kinoza-back/internal/history/repository"
	historyService "kinoza-back/internal/history/service"
	watchlistHandler "kinoza-back/internal/watchlist/handler"
	watchlistRepository "kinoza-back/internal/watchlist/repository"
	watchlistService "kinoza-back/internal/watchlist/service"
	"kinoza-back/pkg/config"
	"kinoza-back/pkg/logger"
	"kinoza-back/pkg/middlewares"
	"kinoza-back/pkg/postgres"
	"kinoza-back/pkg/transaction"

	"github.com/gin-gonic/gin"
)

func main() {
	slog.SetDefault(logger.NewLogger())
	cfg := config.MustLoad()

	db, err := postgres.Connection(*cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		return
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "error", err)
		}
	}()

	tx := transaction.NewTransactor(db)

	userRepo := repository.NewUserRepoImpl(db)
	refreshTokenRepo := repository.NewRefreshTokenRepo(db)

	cookieTTL := int(cfg.Jwt.RefreshTTL.Seconds())

	userService := service.NewUserService(
		userRepo,
		refreshTokenRepo,
		cfg.Jwt.Secret,
		cfg.Jwt.AccessTTL,
		cfg.Jwt.RefreshTTL,
		tx,
	)

	userHandler := handler.NewUserHandler(userService, cookieTTL)

	watchlistRepo := watchlistRepository.NewWatchlistRepository(db)
	watchlistSvc := watchlistService.NewWatchlistService(watchlistRepo, tx)
	watchlistH := watchlistHandler.NewWatchlistHandler(watchlistSvc)

	historyRepo := historyRepository.NewWatchProgressRepository(db)
	historySvc := historyService.NewWatchProgressService(historyRepo)
	historyH := historyHandler.NewWatchProgressHandler(historySvc)

	blockRepo := friendsRepository.NewBlockRepository(db)
	blockSvc := friendsService.NewBlockService(blockRepo)
	blockH := friendsHandler.NewBlockHandler(blockSvc)

	friendReqRepo := friendsRepository.NewFriendRequestRepository(db)
	friendShipRepo := friendsRepository.NewFriendshipRepository(db)
	friendReqSvc := friendsService.NewFriendsService(friendReqRepo, friendShipRepo, tx)
	friendReqH := friendsHandler.NewFriendRequestHandler(friendReqSvc)
	friendShipSvc := friendsService.NewFriendshipService(friendShipRepo)
	friendShipH := friendsHandler.NewFriendshipHandler(friendShipSvc)

	r := gin.New()
	r.Use(
		middlewares.Recovery(),
		middlewares.RequestId(),
		middlewares.Logger(),
		middlewares.Timeout(10*time.Second),
	)

	auth := r.Group("/auth")
	auth.POST("/register", userHandler.Register)
	auth.POST("/login", userHandler.Login)
	auth.POST("/refresh", userHandler.Refresh)

	protected := auth.Group("")
	protected.Use(middlewares.Auth())
	protected.GET("/users/:id", userHandler.GetUserById)
	protected.PATCH("/users/me", userHandler.UpdateUser)
	protected.GET("/users/:userId/tokens", userHandler.GetTokenList)
	protected.DELETE("/tokens/:id", userHandler.RevokeToken)
	protected.DELETE("/users/:userId/tokens", userHandler.RevokeAllTokens)

	watchlist := r.Group("/watchlist")
	watchlist.Use(middlewares.Auth())
	watchlist.GET("", watchlistH.List)
	watchlist.POST("/:titleId", watchlistH.Create)
	watchlist.PATCH("/:titleId", watchlistH.Update)
	watchlist.DELETE("/:titleId", watchlistH.Delete)

	history := r.Group("/history")
	history.Use(middlewares.Auth())
	history.PUT("/:titleId/progress", historyH.Save)
	history.GET("/continue-watching", historyH.ListInProgress)

	blocks := r.Group("/blocks")
	blocks.Use(middlewares.Auth())
	blocks.POST("", blockH.Create)
	blocks.DELETE("", blockH.Unblock)
	blocks.GET("", blockH.List)

	friends := r.Group("/friends")
	friends.Use(middlewares.Auth())
	friends.POST("/requests", friendReqH.Send)
	friends.POST("/requests/:id/accept", friendReqH.Accept)
	friends.POST("/requests/:id/decline", friendReqH.Decline)
	friends.GET("/requests/incoming", friendReqH.ListIncoming)
	friends.GET("/requests/outgoing", friendReqH.ListOutgoing)
	friends.GET("", friendShipH.List)
	friends.DELETE("/:friendId", friendShipH.Delete)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	if err := r.Run(addr); err != nil {
		slog.Error("server stopped", "error", err)
	}
}
