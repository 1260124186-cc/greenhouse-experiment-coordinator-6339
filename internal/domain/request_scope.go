package domain

import "context"

type inboundScopeKey struct{}
type persistenceScopeKey struct{}

func WithInboundScope(ctx context.Context, scope string) context.Context {
	return context.WithValue(ctx, inboundScopeKey{}, scope)
}

func InboundScope(ctx context.Context) string {
	scope, _ := ctx.Value(inboundScopeKey{}).(string)
	return scope
}

func WithPersistenceScope(ctx context.Context, scope string) context.Context {
	return context.WithValue(ctx, persistenceScopeKey{}, scope)
}

func PersistenceScope(ctx context.Context) string {
	scope, _ := ctx.Value(persistenceScopeKey{}).(string)
	return scope
}
