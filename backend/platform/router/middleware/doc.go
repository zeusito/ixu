// Package middleware provides core HTTP middleware for the router package:
// request IDs, panic recovery, structured access logging, and CORS.
//
// Recommended global ordering (first is outermost):
//
//	router.New(
//		middleware.RequestID(),
//		middleware.AccessLog(),
//		middleware.Recover(),
//		middleware.Timeout(20*time.Second),
//		middleware.CORS(cfg),
//	)
//
// RequestID must run first so all log entries carry the request ID. AccessLog
// must wrap Recover so recovered panics are logged as 500 responses. Place
// ClientIPFromHeader only in front of AccessLog when running behind a trusted
// reverse proxy.
package middleware
