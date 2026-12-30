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
	statuses := controllers.NewVerificationStatusController(pool, q)
	resource(mux, auth, "/api/verification-statuses", statuses)

	// Clients
	resource(mux, auth, "/api/addresses", controllers.NewAddressController(pool, q))
	resource(mux, auth, "/api/companies", controllers.NewCompanyController(pool, q))
	resource(mux, auth, "/api/lots", controllers.NewLotController(pool, q))
	resource(mux, auth, "/api/contacts", controllers.NewContactController(pool, q))

	// Background verification
	employees := controllers.NewEmployeeController(pool, q)
	resource(mux, auth, "/api/employees", employees)
	verifications := map[string]*controllers.VerificationController{
		"identity":   controllers.NewIdentityVerificationController(pool, q),
		"education":  controllers.NewEducationVerificationController(pool, q),
		"address":    controllers.NewAddressVerificationController(pool, q),
		"pcc":        controllers.NewPccVerificationController(pool, q),
		"employment": controllers.NewEmploymentVerificationController(pool, q),
		"reference":  controllers.NewReferenceVerificationController(pool, q),
		"icr":        controllers.NewIcrVerificationController(pool, q),
		"document":   controllers.NewDocumentVerificationController(pool, q),
	}
	for kind, c := range verifications {
		resource(mux, auth, "/api/"+kind+"-verifications", c)
	}

	summary := controllers.NewVerificationSummaryController(pool, q)
	mux.Handle("GET /api/verification-summary", auth(http.HandlerFunc(summary.Index)))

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

	// Candidate form, console side: who can be invited, send links, read answers.
	invites := controllers.NewCandidateInviteController(pool, q, cfg.InviteForm.URL, cfg.InviteTTL)
	mux.Handle("GET /api/candidate-invites", auth(http.HandlerFunc(invites.Index)))
	mux.Handle("POST /api/candidate-invites/send", auth(http.HandlerFunc(invites.Send)))
	mux.Handle("GET /api/employees/{id}/invite", auth(http.HandlerFunc(invites.EmployeeInvite)))

	// Candidate form, public: the {token} from the invite link is the only credential.
	form := controllers.NewCandidateFormController(pool, q, uploads)
	const pub = "/api/public/invites/{token}"
	mux.HandleFunc("GET "+pub, form.Config)
	mux.HandleFunc("GET "+pub+"/lookups/states", form.States)
	mux.HandleFunc("GET "+pub+"/lookups/districts", form.Districts)
	mux.HandleFunc("GET "+pub+"/lookups/countries", form.Countries)
	mux.HandleFunc("GET "+pub+"/steps", form.Steps)
	mux.HandleFunc("GET "+pub+"/steps/{step}", form.Step)
	mux.HandleFunc("PUT "+pub+"/steps/{step}", form.SaveStep)
	mux.HandleFunc("POST "+pub+"/uploads", form.Upload)
	mux.HandleFunc("GET "+pub+"/uploads/{name}", form.UploadShow)
	mux.HandleFunc("POST "+pub+"/submit", form.Submit)

	// Staff management of client portal logins.
	clients := controllers.NewClientController(pool, q)
	resource(mux, auth, "/api/clients", clients)
	mux.Handle("GET /api/clients/stats", auth(http.HandlerFunc(clients.Stats)))
	mux.Handle("GET /api/clients/stats/lots", auth(http.HandlerFunc(clients.LotStats)))
	mux.Handle("GET /api/lots/{id}/clients", auth(http.HandlerFunc(clients.LotClients)))
	mux.Handle("PUT /api/lots/{id}/clients", auth(http.HandlerFunc(clients.SetLotClients)))

	// Client portal: /api/client/... Client tokens have their own issuer, so they
	// are refused on staff routes and staff tokens are refused here. Every handler
	// sees only the client's company and assigned lots.
	clientJWT := utils.NewJWTManager(cfg.JWTSecret, cfg.Name+"-client", cfg.JWTTTL)
	client := middleware.AuthenticateClient(clientJWT, controllers.LoadClientScope(q))
	clientAuth := controllers.NewClientAuthController(cfg, pool, q, clientJWT)
	portal := controllers.NewClientPortalController(pool, q)
	mux.HandleFunc("POST /api/client/auth/login", clientAuth.Login)
	mux.HandleFunc("POST /api/client/auth/forgot-password", clientAuth.ForgotPassword)
	mux.HandleFunc("POST /api/client/auth/reset-password", clientAuth.ResetPassword)
	clientRoutes := map[string]http.HandlerFunc{
		"GET /api/client/auth/me":                 clientAuth.Me,
		"GET /api/client/lots":                    portal.Lots,
		"GET /api/client/lots/stats":              stats.Lots,
		"GET /api/client/dashboard":               dashboard.Summary,
		"GET /api/client/verifications/recent":    dashboard.Recent,
		"GET /api/client/employees":               employees.Index,
		"GET /api/client/employees/{id}":          employees.Show,
		"POST /api/client/employees":              employees.Store,
		"GET /api/client/verification-summary":    summary.Index,
		"GET /api/client/verification-statuses":   statuses.Index,
		"GET /api/client/candidate-invites":       invites.Index,
		"POST /api/client/candidate-invites/send": invites.Send,
	}
	for kind, c := range verifications {
		clientRoutes["GET /api/client/"+kind+"-verifications"] = c.ClientIndex
	}
	for pattern, h := range clientRoutes {
		mux.Handle(pattern, client(h))
	}

	// Each frontend may call only its own routes from the browser.
	return middleware.CORS(cfg.CRM.Origins, []middleware.CORSRule{
		{Prefix: "/api/public/invites/", Origins: cfg.InviteForm.Origins},
		{Prefix: "/api/client/", Origins: cfg.ClientDashboard.Origins},
	}, cfg.IsLocal())(mux)
}
