package diagnostic

import (
	"context"
	"errors"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestWrappedFailure(t *testing.T) {
	cause := &mysql.MySQLError{Number: 1049, Message: "private-marker"}
	err := Wrap("ping mysql", cause)
	var driverErr *mysql.MySQLError
	if err.Error() != "ping mysql: mysql error 1049" || !errors.As(err, &driverErr) || driverErr != cause {
		t.Fatalf("unexpected wrapped error: %v", err)
	}
	if !errors.Is(Wrap("ping mysql", context.Canceled), context.Canceled) {
		t.Fatal("lost context cancellation")
	}
}
