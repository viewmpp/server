package server

import (
	"net/http"
)

func (s *Server) routes() http.Handler {
	return s.securityHeaders(s.logRequest(s.recoverPanic(s.top())))
}

func (s *Server) top() *http.ServeMux {
	top := http.NewServeMux()

	top.Handle("GET /static/", s.static())
	top.HandleFunc("GET /favicon.ico", s.icon("favicon.ico"))
	top.HandleFunc("GET /apple-touch-icon.png", s.icon("apple-touch-icon.png"))
	top.HandleFunc("GET /robots.txt", s.robots)
	top.HandleFunc("GET /sitemap.xml", s.sitemap)
	top.HandleFunc("GET /llms.txt", s.llms)

	if s.billingHandler != nil {
		top.HandleFunc("POST /webhooks/paddle", s.billingHandler.Webhook)
	}

	top.Handle("/", s.noStore(s.sameOrigin(s.clientIP(s.withSession(s.authenticate(s.visits.Middleware(s.mux())))))))

	return top
}

func (s *Server) mux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.viewerHandler.Landing)

	mux.HandleFunc("GET /api/v1/healthcheck", s.serverHealthcheck)
	mux.HandleFunc("POST /api/v1/upload", s.fromApp(s.uploadHandler.Upload))
	mux.HandleFunc("POST /api/v1/xlsx", s.fromApp(s.exportHandler.XLSX))
	mux.HandleFunc("POST /api/v1/pdf", s.fromApp(s.exportHandler.PDF))
	mux.HandleFunc("POST /api/v1/report", s.fromApp(s.exportHandler.Report))
	mux.HandleFunc("POST /api/v1/compare", s.fromApp(s.exportHandler.Compare))
	mux.HandleFunc("POST /api/v1/compare/xlsx", s.fromApp(s.requireAuthAPI(s.exportHandler.CompareXLSX)))
	mux.HandleFunc("POST /api/v1/projects", s.fromApp(s.requireAuthAPI(s.projectHandler.Create)))
	mux.HandleFunc("GET /api/v1/projects", s.requireAuthAPI(s.throttle(s.readLimits, "list-ip:", s.projectHandler.Mine)))
	mux.HandleFunc("GET /api/v1/projects/{id}", s.throttle(s.readLimits, "read-ip:", s.projectHandler.Contract))
	mux.HandleFunc("GET /api/v1/projects/{id}/previous", s.throttle(s.readLimits, "read-ip:", s.projectHandler.Previous))
	mux.HandleFunc("POST /api/v1/projects/{id}/versions", s.fromApp(s.requireAuthAPI(s.projectHandler.AddVersion)))

	mux.HandleFunc("GET /api/v1/examples/{name}", s.throttle(s.readLimits, "read-ip:", s.viewerHandler.ExampleContract))
	mux.HandleFunc("GET /api/v1/examples/{name}/report", s.exportHandler.ExampleReport)
	mux.HandleFunc("GET /api/v1/me", s.throttle(s.readLimits, "me-ip:", s.userHandler.Me))
	mux.HandleFunc("POST /api/v1/signals", s.fromApp(s.throttle(s.readLimits, "signal-ip:", s.viewerHandler.Signal)))
	mux.HandleFunc("POST /api/v1/feedback", s.fromApp(s.throttle(s.readLimits, "feedback-ip:", s.viewerHandler.Feedback)))

	mux.HandleFunc("GET /mpp-to-excel", s.projectHandler.ConvertPage)
	mux.HandleFunc("GET /examples", s.viewerHandler.ExamplesPage)
	mux.HandleFunc("GET /example/{name}", s.viewerHandler.ExamplePage)

	mux.HandleFunc("GET /open-mpp-file-without-ms-project", s.viewerHandler.WithoutProjectPage)
	mux.HandleFunc("GET /open-mpp-file-on-mac", s.viewerHandler.MacPage)
	mux.HandleFunc("GET /open-xer-file-without-primavera", s.viewerHandler.XERPage)
	mux.HandleFunc("GET /open-microsoft-project-xml", s.viewerHandler.XMLPage)
	mux.HandleFunc("GET /schedule-comparison", s.viewerHandler.ComparisonPage)
	mux.HandleFunc("GET /lookahead-schedule", s.viewerHandler.LookaheadPage)
	mux.HandleFunc("GET /mpp-to-pdf", s.viewerHandler.PDFPage)
	mux.HandleFunc("GET /mpp-viewer-mac", s.moved("/open-mpp-file-on-mac"))

	mux.HandleFunc("GET /share-a-project-plan", s.viewerHandler.SharePage)
	mux.HandleFunc("GET /pricing", s.viewerHandler.PricingPage)
	mux.HandleFunc("GET /cookies", s.viewerHandler.CookiesPage)
	mux.HandleFunc("GET /privacy", s.viewerHandler.PrivacyPage)
	mux.HandleFunc("GET /terms", s.viewerHandler.TermsPage)
	mux.HandleFunc("GET /refunds", s.viewerHandler.RefundsPage)

	mux.HandleFunc("GET /projects", s.requireAuthUser(s.projectHandler.List))
	mux.HandleFunc("GET /p/{id}", s.throttle(s.readLimits, "page-ip:", s.projectHandler.Page))
	mux.HandleFunc("GET /p/{id}/xlsx", s.throttle(s.exportLimits, "export-ip:", s.projectHandler.Export))
	mux.HandleFunc("POST /p/{id}/unlock", s.projectHandler.Unlock)
	mux.HandleFunc("POST /p/{id}/access", s.requireAuthUser(s.projectHandler.SetAccess))
	mux.HandleFunc("POST /p/{id}/delete", s.requireAuthUser(s.projectHandler.Delete))

	mux.HandleFunc("GET /signup", s.requireAnonymousUser(s.userHandler.SignupPage))
	mux.HandleFunc("POST /signup", s.requireAnonymousUser(s.userHandler.Signup))

	mux.HandleFunc("GET /verify", s.requireAuthUser(s.userHandler.VerifyPage))
	mux.HandleFunc("POST /verify", s.requireAuthUser(s.userHandler.Verify))
	mux.HandleFunc("POST /verify/resend", s.requireAuthUser(s.userHandler.ResendCode))

	mux.HandleFunc("GET /reset", s.userHandler.ForgotPage)
	mux.HandleFunc("POST /reset", s.userHandler.Forgot)
	mux.HandleFunc("GET /reset/{token}", s.userHandler.ResetPage)
	mux.HandleFunc("POST /reset/{token}", s.userHandler.Reset)

	mux.HandleFunc("GET /signin", s.requireAnonymousUser(s.userHandler.SigninPage))
	mux.HandleFunc("POST /signin", s.requireAnonymousUser(s.userHandler.Signin))
	mux.HandleFunc("POST /signout", s.userHandler.Signout)

	mux.HandleFunc("GET /account", s.requireAuthUser(s.userHandler.AccountPage))
	mux.HandleFunc("GET /account/password", s.redirect("/account"))
	mux.HandleFunc("POST /account/password", s.requireAuthUser(s.userHandler.ChangePassword))
	mux.HandleFunc("GET /account/delete", s.redirect("/account"))
	mux.HandleFunc("POST /account/delete", s.requireAuthUser(s.userHandler.DeleteAccount))

	mux.HandleFunc("POST /subscribe", s.requireAuthUser(s.userHandler.Subscribe))

	if s.billingHandler != nil {
		mux.HandleFunc("GET /billing/pay", s.billingHandler.Pay)
		mux.HandleFunc("GET /billing/portal", s.requireAuthUser(s.billingHandler.Portal))
	}

	mux.HandleFunc("/", s.notFound)

	return mux
}
