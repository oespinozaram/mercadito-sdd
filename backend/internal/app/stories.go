package app

import (
	"github.com/gin-gonic/gin"
	adminpkg "github.com/mercadito-biker/backend/internal/admin"
	"github.com/mercadito-biker/backend/internal/auth"
	"github.com/mercadito-biker/backend/internal/chat"
	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/listings"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/promotions"
	"github.com/mercadito-biker/backend/internal/ratings"
	"github.com/mercadito-biker/backend/internal/reports"
	"github.com/mercadito-biker/backend/internal/settings"
	"github.com/mercadito-biker/backend/internal/trust"
	"github.com/mercadito-biker/backend/internal/users"
	"github.com/mercadito-biker/backend/internal/zones"
)

// registerStories monta las rutas de cada historia a medida que se implementan.
func registerStories(d Deps, limits config.RateLimits, s *httpx.Sessions, z *zones.Service, st *settings.Service,
	api, account, session, admin *gin.RouterGroup, r *gin.Engine) {

	hub := d.Hub
	if hub == nil {
		hub = realtime.NewHub()
	}

	usersSvc := &users.Service{DB: d.DB, Cache: d.Cache, Store: d.Store, Settings: st}
	(&users.Handler{Svc: usersSvc}).Register(api, session)

	verify := d.Config.VerifyLimits.WithDefaults()
	authSvc := &auth.Service{DB: d.DB, Cache: d.Cache, Clock: d.Clock, Mailer: d.Mailer, Store: d.Store,
		Zones: z, AppURL: d.Config.AppURL, Sessions: s, ResetEmailPerHour: limits.ResetEmailPerHour,
		VerifyEmailsPerDay: verify.EmailsPerDay}
	(&auth.Handler{Svc: authSvc, Users: usersSvc, Sessions: s, Cache: d.Cache, Limits: limits, Verify: verify}).Register(api, account)

	trustSvc := &trust.Service{DB: d.DB, Cache: d.Cache, Settings: st}
	(&trust.Handler{Svc: trustSvc}).Register(session, admin)

	promoSvc := &promotions.Service{DB: d.DB, Cache: d.Cache, Clock: d.Clock, Store: d.Store, Settings: st}
	(&promotions.Handler{Svc: promoSvc}).Register(api, session, admin)

	listingsSvc := &listings.Service{DB: d.DB, Cache: d.Cache, Clock: d.Clock, Store: d.Store, Users: usersSvc, Zones: z, Hub: hub, ShopPromos: promoSvc.Find}
	(&listings.Handler{Svc: listingsSvc}).Register(api, session)

	ratingsSvc := &ratings.Service{DB: d.DB, Users: usersSvc}
	(&ratings.Handler{Svc: ratingsSvc}).Register(api, session)

	reportsSvc := &reports.Service{DB: d.DB, Clock: d.Clock}
	(&reports.Handler{Svc: reportsSvc}).Register(session, admin)

	adminSvc := &adminpkg.Service{DB: d.DB, Cache: d.Cache, Clock: d.Clock, Hub: hub, Sessions: s, Trust: trustSvc, Users: usersSvc}
	(&adminpkg.Handler{Svc: adminSvc}).Register(admin)

	chatSvc := &chat.Service{DB: d.DB, Clock: d.Clock, Hub: hub, Users: usersSvc}
	(&chat.Handler{Svc: chatSvc, Hub: hub}).Register(session, admin)
	r.GET("/ws", chat.ServeWS(s, hub))
}
