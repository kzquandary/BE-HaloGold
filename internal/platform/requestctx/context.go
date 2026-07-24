package requestctx

import "context"

// key is private so request metadata keys cannot collide with external packages.
type key string

const (
	// requestIDKey stores the correlation identifier for one request.
	requestIDKey key = "request_id"
	// userIDKey stores the authenticated user identifier for one request.
	userIDKey key = "user_id"
	// roleKey stores the authenticated role for one request.
	roleKey key = "role"
)

// WithRequestID returns a child context containing the request correlation ID.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// RequestID retrieves the correlation ID or returns an empty string when absent.
func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}

// WithUser returns a child context containing the authenticated principal.
func WithUser(ctx context.Context, userID int64, role string) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	return context.WithValue(ctx, roleKey, role)
}

// UserID retrieves the authenticated user ID or zero when no principal exists.
func UserID(ctx context.Context) int64 {
	value, _ := ctx.Value(userIDKey).(int64)
	return value
}

// Role retrieves the authenticated role or an empty string when absent.
func Role(ctx context.Context) string {
	value, _ := ctx.Value(roleKey).(string)
	return value
}
