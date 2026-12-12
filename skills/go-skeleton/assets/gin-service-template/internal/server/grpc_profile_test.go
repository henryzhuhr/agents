package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"example.com/gin-layout/internal/diagnostic"
	"example.com/gin-layout/internal/model"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	userv1 "example.com/gin-layout/pkg/grpc/user/v1"
)

type failedUserStore struct{ err error }

func (s failedUserStore) GetByID(context.Context, uint64) (model.User, error) {
	return model.User{}, fmt.Errorf("private-marker: %w", s.err)
}

func TestProfileFailureDetails(t *testing.T) {
	for _, tc := range []struct {
		err     error
		want    codes.Code
		summary string
	}{
		{&mysql.MySQLError{Number: 1205, Message: "private-marker"}, codes.Internal, "mysql error 1205"},
		{errors.New("private-marker"), codes.Internal, "internal error"},
		{context.Canceled, codes.Canceled, ""},
		{context.DeadlineExceeded, codes.DeadlineExceeded, ""},
		{model.ErrUserNotFound, codes.NotFound, ""},
	} {
		var logs bytes.Buffer
		s := &userhandler.Server{
			Logger:       slog.New(slog.NewJSONHandler(&logs, nil)),
			Users:        failedUserStore{tc.err},
			ErrorSummary: diagnostic.Summary,
		}
		_, err := s.GetProfile(t.Context(), &userv1.GetProfileRequest{Id: 1})
		if status.Code(err) != tc.want || strings.Contains(status.Convert(err).Message()+logs.String(), "private-marker") {
			t.Fatalf("code=%s err=%v logs=%s", tc.want, err, &logs)
		}
		if tc.summary == "" {
			if logs.Len() != 0 {
				t.Fatalf("unexpected error log: %s", &logs)
			}
		} else if strings.Count(logs.String(), `"level":"ERROR"`) != 1 || !strings.Contains(logs.String(), tc.summary) {
			t.Fatalf("missing sanitized error: %s", &logs)
		}
	}
}
