package api

// Middleware is handled by chi's built-in middleware in router.go:
//   - chi/middleware.Logger     — logs each request with method, path, status, duration
//   - chi/middleware.Recoverer  — recovers from panics and returns 500
//   - chi/middleware.RequestID  — adds X-Request-Id header
//   - chi/middleware.RealIP     — sets RemoteAddr from X-Forwarded-For
//   - chi/cors.Handler          — handles CORS preflight and headers
//
// Custom middleware can be added here as needed. Example:
//
//   func RateLimiter(next http.Handler) http.Handler {
//       return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//           // TODO: Implement rate limiting
//           next.ServeHTTP(w, r)
//       })
//   }
