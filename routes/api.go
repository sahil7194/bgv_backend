package routes

import (
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"backend_bgv/config"
	db "backend_bgv/db/sqlc"
	"backend_bgv/http/controllers"
	"backend_bgv/http/middleware"
	"backend_bgv/utils"
)

// crudController is implemented by every resource controller.
type crudController interface {
	Index(http.ResponseWriter, *http.Request)
	Store(http.ResponseWriter, *http.Request)
	Show(http.ResponseWriter, *http.Request)
	Update(http.ResponseWriter, *http.Request)
	Destroy(http.ResponseWriter, *http.Request)
	Restore(http.ResponseWriter, *http.Request)
	ForceDelete(http.ResponseWriter, *http.Request)
}

// resource registers the standard authenticated CRUD routes under prefix,
// plus restore and permanent delete for soft-deleted records.
func resource(mux *http.ServeMux, auth func(http.Handler) http.Handler, prefix string, c crudController) {
	mux.Handle("GET "+prefix, auth(http.HandlerFunc(c.Index)))
	mux.Handle("POST "+prefix, auth(http.HandlerFunc(c.Store)))
	mux.Handle("GET "+prefix+"/{id}", auth(http.HandlerFunc(c.Show)))
	mux.Handle("PUT "+prefix+"/{id}", auth(http.HandlerFunc(c.Update)))
	mux.Handle("PATCH "+prefix+"/{id}", auth(http.HandlerFunc(c.Update)))
	mux.Handle("DELETE "+prefix+"/{id}", auth(http.HandlerFunc(c.Destroy)))
	mux.Handle("POST "+prefix+"/{id}/restore", auth(http.HandlerFunc(c.Restore)))
	mux.Handle("DELETE "+prefix+"/{id}/force", auth(http.HandlerFunc(c.ForceDelete)))
}

func Register(cfg config.AppConfig, pool *pgxpool.Pool) http.Handler {
	q := db.New(pool)
	jwt := utils.NewJWTManager(cfg.JWTSecret, cfg.Name, cfg.JWTTTL)
	dataKey := cfg.DataEncryptionKey
	if dataKey == "" {
		dataKey = cfg.JWTSecret
	}
	cipher, err := utils.NewCipher(dataKey)
	if err != nil {
		log.Fatalf("data encryption key: %v", err)
	}
	controllers.SetDataCipher(cipher)
	auth := middleware.Authenticate(jwt)

	authController := controllers.NewAuthController(cfg, pool, q, jwt)

	mux := http.NewServeMux()

	// Public auth routes
	mux.HandleFunc("POST /api/auth/login", authController.Login)
	mux.HandleFunc("POST /api/auth/forgot-password", authController.ForgotPassword)
	mux.HandleFunc("POST /api/auth/reset-password", authController.ResetPassword)

	// Protected routes
	mux.Handle("GET /api/auth/me", auth(http.HandlerFunc(authController.Me)))

	resource(mux, auth, "/api/users", controllers.NewUserController(pool, q))

	// Master tables
	resource(mux, auth, "/api/teams", controllers.NewTeamController(pool, q))
	resource(mux, auth, "/api/levels", controllers.NewLevelController(pool, q))

	// Geography
	resource(mux, auth, "/api/countries", controllers.NewCountryController(pool, q))
	resource(mux, auth, "/api/states", controllers.NewStateController(pool, q))
	resource(mux, auth, "/api/districts", controllers.NewDistrictController(pool, q))
	resource(mux, auth, "/api/talukas", controllers.NewTalukaController(pool, q))

	// Lookup types
	resource(mux, auth, "/api/address-types", controllers.NewAddressTypeController(pool, q))
	resource(mux, auth, "/api/contact-types", controllers.NewContactTypeController(pool, q))
	resource(mux, auth, "/api/verification-statuses", controllers.NewVerificationStatusController(pool, q))

	// Clients
	resource(mux, auth, "/api/addresses", controllers.NewAddressController(pool, q))
	resource(mux, auth, "/api/companies", controllers.NewCompanyController(pool, q))
	resource(mux, auth, "/api/lots", controllers.NewLotController(pool, q))
	resource(mux, auth, "/api/contacts", controllers.NewContactController(pool, q))

	// Background verification
	resource(mux, auth, "/api/employees", controllers.NewEmployeeController(pool, q))
	resource(mux, auth, "/api/identity-verifications", controllers.NewIdentityVerificationController(pool, q))
	resource(mux, auth, "/api/education-verifications", controllers.NewEducationVerificationController(pool, q))
	resource(mux, auth, "/api/address-verifications", controllers.NewAddressVerificationController(pool, q))
	resource(mux, auth, "/api/pcc-verifications", controllers.NewPccVerificationController(pool, q))
	resource(mux, auth, "/api/employment-verifications", controllers.NewEmploymentVerificationController(pool, q))
	resource(mux, auth, "/api/reference-verifications", controllers.NewReferenceVerificationController(pool, q))
	resource(mux, auth, "/api/icr-verifications", controllers.NewIcrVerificationController(pool, q))
	resource(mux, auth, "/api/document-verifications", controllers.NewDocumentVerificationController(pool, q))

	mux.Handle("GET /api/verification-summary", auth(http.HandlerFunc(controllers.NewVerificationSummaryController(pool, q).Index)))

	// Dashboard and header search
	dashboard := controllers.NewDashboardController(pool, q)
	mux.Handle("GET /api/dashboard", auth(http.HandlerFunc(dashboard.Summary)))
	mux.Handle("GET /api/dashboard/summary", auth(http.HandlerFunc(dashboard.Summary))) // alias
	mux.Handle("GET /api/verifications/recent", auth(http.HandlerFunc(dashboard.Recent)))
	mux.Handle("GET /api/employees/{id}/verification-progress", auth(http.HandlerFunc(dashboard.EmployeeProgress)))
	mux.Handle("GET /api/search", auth(http.HandlerFunc(dashboard.Search)))

	// Stats: counts a page shows, in one call each.
	stats := controllers.NewStatsController(pool, q)
	mux.Handle("GET /api/companies/{id}/stats", auth(http.HandlerFunc(stats.Company)))
	mux.Handle("GET /api/lots/stats", auth(http.HandlerFunc(stats.Lots)))
	mux.Handle("GET /api/verifications/{type}/status-counts", auth(http.HandlerFunc(stats.VerificationStatuses)))

	// Verification files: the returned path goes in a verification's *_file columns.
	uploads := controllers.NewUploadController(cfg.UploadDir, cfg.UploadMaxMB)
	mux.Handle("POST /api/uploads", auth(http.HandlerFunc(uploads.Store)))
	mux.Handle("GET /api/uploads/{name}", auth(http.HandlerFunc(uploads.Show)))

	return middleware.CORS(cfg.CORSAllowedOrigins, cfg.IsLocal())(mux)
}
