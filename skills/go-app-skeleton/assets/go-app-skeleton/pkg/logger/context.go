package logger

import (
	"context"
	"log/slog"
	"slices"
)

type attrsKey struct{}

// WithContextAttrs adds trusted correlation fields (for example trace_id/span_id).
// Transport/telemetry adapters extract and validate IDs before calling this.
// A later binding replaces an earlier correlation field of the same name.
func WithContextAttrs(ctx context.Context, attrs ...slog.Attr) context.Context {
	merged := ContextAttrs(ctx)
	for _, attr := range attrs {
		i := slices.IndexFunc(merged, func(a slog.Attr) bool { return attr.Key != "" && a.Key == attr.Key })
		if i < 0 {
			merged = append(merged, attr)
		} else {
			merged[i] = attr
		}
	}
	return context.WithValue(ctx, attrsKey{}, merged)
}

// ContextAttrs returns a copy so callers cannot mutate another request's fields.
func ContextAttrs(ctx context.Context) []slog.Attr {
	if ctx == nil {
		return nil
	}
	attrs, _ := ctx.Value(attrsKey{}).([]slog.Attr)
	return slices.Clone(attrs)
}
