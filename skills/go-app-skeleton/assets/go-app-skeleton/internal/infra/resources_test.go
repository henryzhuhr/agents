package infra

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

type testCloser struct{ closed bool }

func (c *testCloser) Close() error { c.closed = true; return nil }

func TestReadinessIgnoresDegradableResources(t *testing.T) {
	resources := &Resources{}
	cache := &testCloser{}
	database := &testCloser{}
	unavailable := errors.New("unavailable")
	resources.Add("redis", cache, func(context.Context) error { return unavailable }, Degradable)
	resources.Add("mysql", database, func(context.Context) error { return nil }, Critical)
	if err := resources.Ping(context.Background()); err != nil {
		t.Fatalf("degradable dependency affected readiness: %v", err)
	}
	if err := resources.Close(); err != nil || !cache.closed || !database.closed {
		t.Fatalf("both dependencies must be closed: %v", err)
	}
}

func TestReadinessReportsRequiredResourceFailure(t *testing.T) {
	resources := &Resources{}
	unavailable := errors.New("unavailable")
	resources.Add("mysql", &testCloser{}, func(context.Context) error { return unavailable }, Critical)
	err := resources.Ping(context.Background())
	if !errors.Is(err, unavailable) || !strings.Contains(err.Error(), "mysql") {
		t.Fatalf("expected named dependency error, got %v", err)
	}
}

type closeFunc func() error

func (f closeFunc) Close() error { return f() }

func TestCloseReversesOrderAndJoinsErrorsOnce(t *testing.T) {
	var closed []string
	var resources Resources
	first, last := errors.New("first failure"), errors.New("last failure")
	for _, item := range []struct {
		name string
		err  error
	}{{"first", first}, {"middle", nil}, {"last", last}} {
		resources.Add(item.name, closeFunc(func() error {
			closed = append(closed, item.name)
			return item.err
		}), nil, Degradable)
	}
	for range 2 {
		err := resources.Close()
		if !errors.Is(err, first) || !errors.Is(err, last) {
			t.Fatalf("lost cleanup error: %v", err)
		}
	}
	if !slices.Equal(closed, []string{"last", "middle", "first"}) {
		t.Fatalf("close order=%v", closed)
	}
}
