package database

import (
	"context"
	"testing"

	"school-management-system/internal/config"
)

func TestConnectTimetablePublisherDisabledWithoutCredentials(t *testing.T) {
	pool, err := ConnectTimetablePublisher(context.Background(), config.Config{})
	if err != nil {
		t.Fatalf("ConnectTimetablePublisher returned error with publisher disabled: %v", err)
	}
	if pool != nil {
		pool.Close()
		t.Fatal("ConnectTimetablePublisher returned a pool without publisher credentials")
	}
}

func TestConnectTimetablePublisherRejectsPartialCredentials(t *testing.T) {
	cfg := config.Config{TimetablePublisherDBUser: "school_timetable_publisher"}
	pool, err := ConnectTimetablePublisher(context.Background(), cfg)
	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("ConnectTimetablePublisher accepted a partial credential pair")
	}
	if pool != nil {
		pool.Close()
		t.Fatal("ConnectTimetablePublisher returned a pool for invalid credentials")
	}
}

func TestConnectTimetablePublisherRejectsRuntimeIdentity(t *testing.T) {
	cfg := config.Config{
		TimetablePublisherDBUser:     "school_runtime",
		TimetablePublisherDBPassword: "not-used",
	}
	pool, err := ConnectTimetablePublisher(context.Background(), cfg)
	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("ConnectTimetablePublisher accepted the runtime database identity")
	}
	if pool != nil {
		pool.Close()
		t.Fatal("ConnectTimetablePublisher returned a pool for an unapproved identity")
	}
}

func TestValidateDatabaseIdentityPreservesWhitespacePassword(t *testing.T) {
	if err := validateDatabaseIdentity("school_runtime", "   "); err != nil {
		t.Fatalf("rejected a non-empty whitespace password: %v", err)
	}
}

func TestValidateDatabaseIdentityRejectsMissingCredentials(t *testing.T) {
	for _, tc := range []struct {
		name     string
		username string
		password string
	}{
		{name: "empty username", username: "", password: "secret"},
		{name: "whitespace username", username: "   ", password: "secret"},
		{name: "empty password", username: "school_runtime", password: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateDatabaseIdentity(tc.username, tc.password); err == nil {
				t.Fatal("accepted incomplete database credentials")
			}
		})
	}
}


func TestConnectTimetablePublisherRequiresExplicitMaxConns(t *testing.T) {
	cfg := config.Config{
		TimetablePublisherDBUser:     "school_timetable_publisher",
		TimetablePublisherDBPassword: "dedicated-test-secret",
	}
	pool, err := ConnectTimetablePublisher(context.Background(), cfg)
	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("publisher pool opened without an explicit maximum connection count")
	}
	if pool != nil {
		pool.Close()
		t.Fatal("publisher pool returned despite missing maximum connection count")
	}
}
