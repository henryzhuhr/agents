// Package handler implements standard slog handlers backed by logging engines.
package handler

import (
	"context"
	"log/slog"
	"os"
	"runtime"
	"slices"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Options controls slog-specific behavior. Core filters still apply.
// ContextAttrs must be safe for concurrent use and return only trusted fields.
type Options struct {
	Level           slog.Leveler
	AddSource       bool
	StacktraceLevel *slog.Level
	ContextAttrs    func(context.Context) []slog.Attr
}

type scopedAttrs struct {
	groups []string
	attrs  []slog.Attr
}

// ZapHandler forwards slog records through Core.Check, preserving sampling.
// The supplied Core and Options callbacks must be safe for concurrent use.
type ZapHandler struct {
	core        zapcore.Core
	errorOutput zapcore.WriteSyncer
	opts        Options
	groups      []string
	bound       []scopedAttrs
}

var _ slog.Handler = (*ZapHandler)(nil)

// NewZap creates a handler over a caller-owned Core; it does not close or sync it.
func NewZap(core zapcore.Core, opts Options) *ZapHandler {
	if opts.StacktraceLevel != nil {
		level := *opts.StacktraceLevel
		opts.StacktraceLevel = &level
	}
	return &ZapHandler{core: core, opts: opts, errorOutput: zapcore.Lock(os.Stderr)}
}

// Enabled implements [slog.Handler.Enabled].
func (h *ZapHandler) Enabled(_ context.Context, level slog.Level) bool {
	return (h.opts.Level == nil || level >= h.opts.Level.Level()) && h.core.Enabled(zapLevel(level))
}

// Handle implements [slog.Handler.Handle].
func (h *ZapHandler) Handle(ctx context.Context, r slog.Record) error {
	if !h.Enabled(ctx, r.Level) {
		return nil
	}
	entry := zapcore.Entry{Time: r.Time, Level: zapLevel(r.Level), Message: r.Message}
	if h.opts.AddSource && r.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
		entry.Caller = zapcore.EntryCaller{Defined: true, PC: frame.PC, File: frame.File, Line: frame.Line, Function: frame.Function}
	}
	if h.opts.StacktraceLevel != nil && r.Level >= *h.opts.StacktraceLevel {
		// Core does not inherit zap.AddStacktrace. Capture only for this policy.
		entry.Stack = zap.StackSkip("", 1).String
	}
	checked := h.core.Check(entry, nil)
	if checked == nil {
		return nil
	}
	// Core.Check bypasses zap.Logger, which normally supplies ErrorOutput.
	if checked.ErrorOutput == nil {
		checked.ErrorOutput = h.errorOutput
	}
	root := &attrNode{}
	for _, batch := range h.bound {
		root.add(batch.groups, batch.attrs)
	}
	attrs := make([]slog.Attr, 0, r.NumAttrs())
	r.Attrs(func(a slog.Attr) bool { attrs = append(attrs, a); return true })
	attrs = resolveAttrs(attrs)
	if h.opts.ContextAttrs != nil {
		correlation := resolveAttrs(h.opts.ContextAttrs(ctx))
		if len(h.groups) == 0 && len(correlation) != 0 {
			// Transport logs may repeat IDs explicitly for plain slog handlers.
			// Omit only identical root strings, preserving groups and record fields.
			correlation = slices.DeleteFunc(correlation, func(a slog.Attr) bool {
				return a.Value.Kind() == slog.KindString && slices.ContainsFunc(attrs, a.Equal)
			})
		}
		root.add(nil, correlation)
	}
	root.add(h.groups, attrs)
	checked.Write(root.fields()...)
	// CheckedEntry reports sink failures through zap's error output.
	return nil
}

// WithAttrs implements [slog.Handler.WithAttrs].
func (h *ZapHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	resolved := resolveAttrs(attrs)
	if len(resolved) == 0 {
		return h
	}
	next := *h
	next.bound = append(slices.Clone(h.bound), scopedAttrs{groups: slices.Clone(h.groups), attrs: resolved})
	return &next
}

// WithGroup implements [slog.Handler.WithGroup].
func (h *ZapHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	next := *h
	next.groups = append(slices.Clone(h.groups), name)
	return &next
}

// Resolve bound LogValuers at binding time and recursively own their groups.
func resolveAttrs(attrs []slog.Attr) []slog.Attr {
	out := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			continue
		}
		if a.Value.Kind() == slog.KindGroup {
			children := resolveAttrs(a.Value.Group())
			if len(children) == 0 {
				continue
			}
			if a.Key == "" {
				out = append(out, children...)
				continue
			}
			a.Value = slog.GroupValue(children...)
		}
		out = append(out, a)
	}
	return out
}

// Nodes merge the same WithGroup scope across bound and per-record fields.
// Explicit slog.Group attributes remain distinct fields, preserving duplicates.
type attrNode struct {
	values []nodeValue
}
type nodeValue struct {
	attr  slog.Attr
	name  string
	group *attrNode
}

func (n *attrNode) add(groups []string, attrs []slog.Attr) {
	if len(attrs) == 0 {
		return
	}
	for _, name := range groups {
		var child *attrNode
		for _, value := range n.values {
			if value.group != nil && value.name == name {
				child = value.group
				break
			}
		}
		if child == nil {
			child = &attrNode{}
			n.values = append(n.values, nodeValue{name: name, group: child})
		}
		n = child
	}
	for _, a := range attrs {
		n.values = append(n.values, nodeValue{attr: a})
	}
}
func (n *attrNode) fields() []zapcore.Field {
	fields := make([]zapcore.Field, 0, len(n.values))
	for _, value := range n.values {
		if value.group != nil {
			fields = append(fields, zap.Object(value.name, value.group))
			continue
		}
		a := value.attr
		v := a.Value
		switch v.Kind() {
		case slog.KindBool:
			fields = append(fields, zap.Bool(a.Key, v.Bool()))
		case slog.KindInt64:
			fields = append(fields, zap.Int64(a.Key, v.Int64()))
		case slog.KindUint64:
			fields = append(fields, zap.Uint64(a.Key, v.Uint64()))
		case slog.KindFloat64:
			fields = append(fields, zap.Float64(a.Key, v.Float64()))
		case slog.KindString:
			fields = append(fields, zap.String(a.Key, v.String()))
		case slog.KindDuration:
			fields = append(fields, zap.Duration(a.Key, v.Duration()))
		case slog.KindTime:
			fields = append(fields, zap.Time(a.Key, v.Time()))
		case slog.KindGroup:
			child := &attrNode{}
			child.add(nil, v.Group())
			fields = append(fields, zap.Object(a.Key, child))
		default:
			fields = append(fields, zap.Any(a.Key, v.Any()))
		}
	}
	return fields
}
func (n *attrNode) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	for _, field := range n.fields() {
		field.AddTo(enc)
	}
	// Field.AddTo reports encoding errors as structured <key>Error fields.
	return nil
}
