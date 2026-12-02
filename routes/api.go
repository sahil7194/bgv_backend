package routes

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"backend_bgv/config"
	db "backend_bgv/db/sqlc"
	"backend_bgv/http/controllers"
	"backend_bgv/http/middleware"
	"backend_bgv/utils"
)

func Register(cfg config.AppConfig, pool *pgxpool.Pool) http.Handler {
	q := db.New(pool)
	jwt := utils.NewJWTManager(cfg.JWTSecret, cfg.Name, cfg.JWTTTL)
	auth := middleware.Authenticate(jwt)

	authController := controllers.NewAuthController(cfg, pool, q, jwt)

	mux := http.NewServeMux()

	// Public auth routes
	mux.HandleFunc("POST /api/auth/login", authController.Login)
	mux.HandleFunc("POST /api/auth/forgot-password", authController.ForgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password", authController.ResetPassword)

	// Protected routes
	mux.Handle("GET /api/auth/me", auth(http.HandlerFunc(authController.Me)))

	return mux
}
