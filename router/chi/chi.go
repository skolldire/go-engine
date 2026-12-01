package chi

import (
	"net/http"

	native "github.com/go-chi/chi/v5"
	"github.com/skolldire/go-engine/router"
)

// Adapter combines a native chi mux with the shared neutral router policy, without implicit middleware.
type Adapter struct {
	mux     *native.Mux
	handler http.Handler
}

// New validates explicit configuration and constructs an independent instance. See Dependencies and the module README for transferred versus borrowed resources; caller-specific fields are not defaulted.
func New(cfg router.Config) (*Adapter, error) {
	p, e := router.NewPolicy(cfg)
	if e != nil {
		return nil, e
	}
	mux := native.NewMux()
	return &Adapter{mux: mux, handler: p.Wrap(mux)}, nil
}

// Native returns the native chi mux. Complete registration before serving; concurrent registration is the caller's responsibility.
func (a *Adapter) Native() *native.Mux { return a.mux }

// Handler returns the HTTP handler with its configured policy; registration must finish before concurrent serving.
func (a *Adapter) Handler() http.Handler { return a.handler }
