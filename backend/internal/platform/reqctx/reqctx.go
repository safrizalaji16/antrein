// Package reqctx carries request-scoped audit context without domain meaning.
package reqctx

import (
	"context"

	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
)

// Meta identifies one request or job run.
type Meta struct {
	RequestID string
	IP        string
	UserAgent string
}

type key struct{}

func With(ctx context.Context, meta Meta) context.Context {
	return context.WithValue(ctx, key{}, meta)
}

// From always returns a usable request ID so audit writes never lose context.
func From(ctx context.Context) Meta {
	meta, _ := ctx.Value(key{}).(Meta)
	if meta.RequestID == "" {
		meta.RequestID = ids.New()
	}
	return meta
}
