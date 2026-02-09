package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

// Concept: Each client has a bucket that holds tokens. Each request consumes
// one token. Tokens refill at a constant rate. If bucket is empty, reject.
//
// Example: 10 tokens max, refill 1 token per second
// - Allows burst of 10 requests
// - Sustained rate of 1 request/second
//


type Bucket struct {
	token      float64
	maxTokens  float64
	refillRate float64
	lastRefill time.Time
	mu         sync.Mutex
}

type RateLimiter struct {
	buckets         map[string]*Bucket // key = client indentifier, e.g IP
	mu              sync.RWMutex       //protect map acess
	maxTokens       float64
	refillRate      float64
	cleanupInterval time.Duration
}

func NewRateLimiter(maxTokens, refillRate float64) *RateLimiter {
	rl := &RateLimiter{
		buckets:         make(map[string]*Bucket),
		maxTokens:       maxTokens,
		refillRate:      refillRate,
		cleanupInterval: 5 * time.Minute,
	}
	// Start cleanup goroutine
	go rl.cleanup()
	return rl
}

// Create getBucket method
// - func (rl *RateLimiter) getBucket(key string) *Bucket
// - Lock the map (RLock for read, Lock for write)
// - If bucket exists, return it
// - If not, create new bucket with maxTokens and current time
// - Add to map and return

func (rl *RateLimiter) getBucket(key string) *Bucket {
	// Try to get existing bucket (read lock)
	rl.mu.RLock()
	bucket, exists := rl.buckets[key]
	rl.mu.RUnlock()

	if exists {
		return bucket
	}

	// Create new bucket (write lock)
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Double-check after acquiring write lock
	if bucket, exists = rl.buckets[key]; exists {
		return bucket
	}

	// Create new bucket with full tokens
	bucket = &Bucket{
		token:      rl.maxTokens,
		maxTokens:  rl.maxTokens,
		refillRate: rl.refillRate,
		lastRefill: time.Now(),
	}
	rl.buckets[key] = bucket
	return bucket
}

// Create refill method on Bucket
// - func (b *Bucket) refill()
// - Calculate time elapsed since lastRefill
// - Add tokens: elapsed.Seconds() * refillRate
// - Cap at maxTokens
// - Update lastRefill to now

func (b *Bucket) refill() {
	now := time.Now()
	elapsed := now.Sub(b.lastRefill)

	// Calculate tokens to add based on elapsed time
	tokensToAdd := elapsed.Seconds() * b.refillRate

	// Add tokens, but cap at maxTokens
	b.token = b.token + tokensToAdd
	if b.token > b.maxTokens {
		b.token = b.maxTokens
	}

	// Update last refill time
	b.lastRefill = now
}

// Create Allow method
// - func (rl *RateLimiter) Allow(key string) bool
// - Get bucket for key (STEP 4)
// - Lock the bucket (b.mu.Lock())
// - Refill the bucket (STEP 5)
// - If tokens >= 1:
//     - Subtract 1 token
//     - Return true (allow request)
// - Else:
//     - Return false (reject request)

func (rl *RateLimiter) Allow(key string) bool {
	// Get bucket for this client
	bucket := rl.getBucket(key)

	// Lock the bucket (not the rate limiter map)
	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	// Refill tokens based on elapsed time
	bucket.refill()

	// Check if we have at least 1 token
	if bucket.token >= 1 {
		bucket.token--
		return true
	}

	// No tokens available
	return false
}

// Create cleanup goroutine
// - Run every cleanupInterval (e.g., 5 minutes)
// - Lock the buckets map
// - Remove buckets that haven't been used for a while
// - Prevents memory leak from inactive clients

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.cleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for key, bucket := range rl.buckets {
			bucket.mu.Lock()
			// Remove if bucket hasn't been used for 2x cleanup interval
			if time.Since(bucket.lastRefill) > rl.cleanupInterval*2 {
				delete(rl.buckets, key)
			}
			bucket.mu.Unlock()
		}
		rl.mu.Unlock()
	}
}

// Create the middleware function
// - func (rl *RateLimiter) Middleware(next http.Handler) http.Handler
// - Return http.HandlerFunc:
//     - Extract client key (IP address from r.RemoteAddr)
//     - Call rl.Allow(key)
//     - If false: http.Error(w, "Too Many Requests", 429); return
//     - If true: next.ServeHTTP(w, r)

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract client IP as key
		key := getClientIP(r)

		// Check if request is allowed
		if !rl.Allow(key) {
			// STEP 9: Add rate limit headers
			w.Header().Set("X-RateLimit-Limit", formatFloat(rl.maxTokens))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("Retry-After", "1")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		// Add rate limit headers for successful requests
		bucket := rl.getBucket(key)
		bucket.mu.Lock()
		remaining := bucket.token
		bucket.mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", formatFloat(rl.maxTokens))
		w.Header().Set("X-RateLimit-Remaining", formatFloat(remaining))

		next.ServeHTTP(w, r)
	})
}

// (Optional) Add response headers
// - X-RateLimit-Limit: maxTokens
// - X-RateLimit-Remaining: current tokens
// - X-RateLimit-Reset: seconds until full refill
// - Retry-After: seconds until next token (when rejected)

// Helper function to extract client IP
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take first IP if multiple
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		return ip[:idx]
	}
	return ip
}

// Helper to format float for headers
func formatFloat(f float64) string {
	return strings.TrimRight(strings.TrimRight(
		strings.Replace(string(rune(int(f)+'0')), ".", "", 1), "0"), ".")
}

// (Optional) Create endpoint-specific limiters
// - LoginLimiter: stricter (5 attempts per minute)
// - APILimiter: more lenient (100 requests per minute)
// - Use different keys: IP for login, userID for authenticated routes

// NewLoginLimiter creates a strict rate limiter for login endpoints
func NewLoginLimiter() *RateLimiter {
	return NewRateLimiter(5, 0.1) // 5 max, refill 1 per 10 seconds
}

// NewAPILimiter creates a lenient rate limiter for general API
func NewAPILimiter() *RateLimiter {
	return NewRateLimiter(100, 10) // 100 max, refill 10 per second
}


// USAGE IN ROUTER (example)
//
// limiter := middleware.NewRateLimiter(100, 10) // 100 max, 10/sec refill
// loginLimiter := middleware.NewRateLimiter(5, 0.1) // 5 max, 1 per 10sec
//
// // Apply globally
// handler = limiter.Middleware(handler)
//
// // Or per-route
// mux.Handle("/login", loginLimiter.Middleware(loginHandler))
//
