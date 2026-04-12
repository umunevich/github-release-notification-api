package restapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/umunevich/github-release-notification-api/internal/usecase/confirm"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscribe"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscriptions"
	"github.com/umunevich/github-release-notification-api/internal/usecase/unsubscribe"
)

type Handler struct {
	subscribeUC   subscribe.Subscribe
	confirmUC     confirm.Confirm
	unsubscribeUC unsubscribe.Unsubscribe
	getSubsUC     subscriptions.GetSubscriptions
}

func NewHandler(
	s subscribe.Subscribe,
	c confirm.Confirm,
	u unsubscribe.Unsubscribe,
	gs subscriptions.GetSubscriptions,
) *Handler {
	return &Handler{
		subscribeUC:   s,
		confirmUC:     c,
		unsubscribeUC: u,
		getSubsUC:     gs,
	}
}

func NewRouter(handler *Handler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/api", func(r chi.Router) {
		handler.RegisterRoutes(r)
	})

	return r
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/subscribe", func(r chi.Router) {
		r.Post("/", h.Subscribe)
	})

	r.Route("/confirm", func(r chi.Router) {
		r.Get("/{token}", h.Confirm)
	})

	r.Route("/unsubscribe", func(r chi.Router) {
		r.Get("/{token}", h.Unsubscribe)
	})

	r.Route("/subscriptions", func(r chi.Router) {
		r.Get("/", h.GetSubscriptions)
	})
}
