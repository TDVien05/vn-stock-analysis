package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger is a dependency checked by /readyz.
type Pinger interface {
	Ping(ctx context.Context) error
}

// EngineOptions configures the base engine.
type EngineOptions struct {
	Log         *slog.Logger
	CORSOrigins []string
	// TrustedProxies are the peers whose X-Forwarded-For is believed; empty means the socket address is
	// the client. Without this Gin trusts every peer and anyone can fake the IP the rate limits key on.
	TrustedProxies []string
	Ready          map[string]Pinger
}

// NewEngine builds the Gin engine with the common middleware and the health routes. Each feature then
// registers its own routes on a group of this engine (see the feature's adapter/in/http Routes).
func NewEngine(o EngineOptions) *gin.Engine {
	r := gin.New()
	if err := r.SetTrustedProxies(o.TrustedProxies); err != nil {
		panic(err) // config validates the list at startup
	}
	r.Use(gin.Recovery(), RequestID(), Logger(o.Log), CORS(o.CORSOrigins))

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", readyz(o.Ready))
	r.NoRoute(func(c *gin.Context) { AbortError(c, http.StatusNotFound, CodeNotFound, "route not found") })
	return r
}

func readyz(deps map[string]Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		status := gin.H{}
		code := http.StatusOK
		for name, p := range deps {
			if err := p.Ping(ctx); err != nil {
				status[name] = "down"
				code = http.StatusServiceUnavailable
				continue
			}
			status[name] = "up"
		}
		c.JSON(code, status)
	}
}
