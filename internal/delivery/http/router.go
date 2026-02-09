package http

import (
	"net/http"

	"github.com/Pkra99/go_auth/internal/delivery/http/handler"
	"github.com/Pkra99/go_auth/internal/delivery/http/middleware"
)

// Router struct holds handlers
type Router struct {
	authHandler *handler.AuthHandler
	userHandler *handler.UserHandler
}

func NewRouter(authHandler *handler.AuthHandler, userHandler *handler.UserHandler) *Router {
	return &Router{
		authHandler: authHandler,
		userHandler: userHandler,
	}
}

// PUBLIC:
//   POST /auth/register   -> Register new user
//   POST /auth/login      -> Login, get tokens
//   POST /auth/refresh    -> Refresh access token
//
// PROTECTED (requires Bearer token):
//   POST /auth/logout     -> Invalidate token
//   GET  /auth/verify     -> Verify token is valid
//   GET  /users/me        -> Get current user profile
//   PUT  /users/me        -> Update profile
//   POST /users/password  -> Change password
//   DELETE /users/me      -> Delete account

// TODO: implement specific ratelimiter to login

func (rt *Router) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("POST /auth/register", rt.authHandler.Register)
	mux.HandleFunc("POST /auth/login", rt.authHandler.Login)
	mux.HandleFunc("POST /auth/refresh", rt.authHandler.RefreshToken)

	// Protected users routes
	mux.Handle("GET /users/me", middleware.Authenticate(
		http.HandlerFunc(rt.userHandler.GetProfile),
	))
	mux.Handle("PUT /users/me", middleware.Authenticate(
		http.HandlerFunc(rt.userHandler.UpdateProfile),
	))
	mux.Handle("POST /users/password", middleware.Authenticate(
		http.HandlerFunc(rt.userHandler.UpdatePassword),
	))
	mux.Handle("DELETE /users/me", middleware.Authenticate(
		http.HandlerFunc(rt.userHandler.DeleteAccount),
	))

	// Protected auth routes
	mux.Handle("POST /auth/logout", middleware.Authenticate(
		http.HandlerFunc(rt.authHandler.Logout),
	))
	mux.Handle("GET /auth/verify", middleware.Authenticate(
		http.HandlerFunc(rt.authHandler.VerifyToken),
	))

	// orders matters in middlewares
	var h http.Handler = mux
	h = middleware.Logging(h)
	h = middleware.CORS(middleware.DefaultCORSConfig())(h)
	rateLimiter := middleware.NewAPILimiter()
	h = rateLimiter.Middleware(h)

	return h
}