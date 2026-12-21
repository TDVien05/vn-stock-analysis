package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const ctxRequestID = "request_id"

// RateLimiter counts attempts per key inside a fixed window.
type RateLimiter interface {
	// Allow returns false when key has used up limit attempts in the window.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

// RequestID sets X-Request-ID (keeps a sane incoming one).
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" || len(id) > 64 {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		c.Set(ctxRequestID, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// RequestIDOf returns the request ID set by the RequestID middleware.
func RequestIDOf(c *gin.Context) string { return c.GetString(ctxRequestID) }

// Logger logs one line per request: no bodies, no headers, no tokens.
func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.LogAttrs(c.Request.Context(), slog.LevelInfo, "http request",
			slog.String("request_id", RequestIDOf(c)),
			slog.String("method", c.Request.Method),
			slog.String("route", c.FullPath()),
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
		)
	}
}

// CORS allows the listed origins with credentials (cookies).
func CORS(origins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && slices.Contains(origins, origin) {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Add("Vary", "Origin")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// MaxJSONBody is the size cap for plain JSON routes.
const MaxJSONBody = 64 << 10

// LimitBody makes reading more than n bytes of the request body fail, so binding it answers 400.
func LimitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}

// RateLimit allows limit requests per client IP and route in each window.
// If Redis is down the request goes through (fail open) and the error is logged.
func RateLimit(rl RateLimiter, name string, limit int, window time.Duration, log *slog.Logger) gin.HandlerFunc {
	return RateLimitWith(rl, name, limit, window, log, nil)
}

// RateLimitWith is RateLimit with a custom answer for a refused request, for routes a browser navigates to
// (a JSON 429 is a blank page there). onLimited must abort the request; nil gives the JSON 429.
func RateLimitWith(rl RateLimiter, name string, limit int, window time.Duration, log *slog.Logger, onLimited func(*gin.Context)) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 500*time.Millisecond)
		defer cancel()
		ok, err := rl.Allow(ctx, name+":"+c.ClientIP(), limit, window)
		if err != nil {
			log.WarnContext(c.Request.Context(), "rate limiter unavailable", "err", err, "request_id", RequestIDOf(c))
			c.Next()
			return
		}
		if !ok {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			if onLimited != nil {
				onLimited(c)
				return
			}
			AbortError(c, http.StatusTooManyRequests, CodeRateLimited, "too many attempts")
			return
		}
		c.Next()
	}
}
