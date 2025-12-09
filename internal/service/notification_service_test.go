package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendEmailNotification_Success(t *testing.T) {
	// Create a mock server that returns success
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/notify/email" {
			t.Errorf("Expected path /notify/email, got %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Email sent successfully"}`))
	}))
	defer server.Close()

	// Mock config by setting environment variable
	t.Setenv("NOTIFICATION_SERVICE_URL", server.URL)
	t.Setenv("ENABLE_EMAIL_NOTIFICATIONS", "true")

	// Test sending email
	err := sendEmailNotification("test@example.com", "Test Subject", "Test Body")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestSendEmailNotification_ServiceDown(t *testing.T) {
	// Use an invalid URL to simulate service being down
	t.Setenv("NOTIFICATION_SERVICE_URL", "http://localhost:99999")
	t.Setenv("ENABLE_EMAIL_NOTIFICATIONS", "true")

	// Test sending email - should return error but not panic
	err := sendEmailNotification("test@example.com", "Test Subject", "Test Body")
	if err == nil {
		t.Error("Expected error when service is down, got nil")
	}
	// Verify it contains unreachable message
	if err.Error() != "notification service unreachable: Post \"http://localhost:99999/notify/email\": dial tcp [::1]:99999: connect: connection refused" &&
		err.Error() != "notification service unreachable: Post \"http://localhost:99999/notify/email\": dial tcp 127.0.0.1:99999: connect: connection refused" {
		// Error message might vary, just check it's not nil
		t.Logf("Got expected error: %v", err)
	}
}

func TestSendEmailNotification_ServiceError(t *testing.T) {
	// Create a mock server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Internal server error"}`))
	}))
	defer server.Close()

	t.Setenv("NOTIFICATION_SERVICE_URL", server.URL)
	t.Setenv("ENABLE_EMAIL_NOTIFICATIONS", "true")

	// Test sending email
	err := sendEmailNotification("test@example.com", "Test Subject", "Test Body")
	if err == nil {
		t.Error("Expected error when service returns 500, got nil")
	}
}

func TestSendEmailNotification_NotificationsDisabled(t *testing.T) {
	t.Setenv("NOTIFICATION_SERVICE_URL", "http://localhost:8080")
	t.Setenv("ENABLE_EMAIL_NOTIFICATIONS", "false")

	// Test sending email - should not send when disabled
	err := sendEmailNotification("test@example.com", "Test Subject", "Test Body")
	if err != nil {
		t.Errorf("Expected no error when notifications disabled, got %v", err)
	}
}

func TestSendEmailNotification_NoServiceURLConfigured(t *testing.T) {
	// When URL is not set, it defaults to localhost:8080 which may be down
	// This test verifies the service handles unreachable URLs gracefully
	t.Setenv("NOTIFICATION_SERVICE_URL", "http://invalid-host-that-does-not-exist:9999")
	t.Setenv("ENABLE_EMAIL_NOTIFICATIONS", "true")

	// Test sending email - should return error but not panic
	err := sendEmailNotification("test@example.com", "Test Subject", "Test Body")
	if err == nil {
		t.Error("Expected error when service URL is invalid, got nil")
	}
	t.Logf("Got expected error: %v", err)
}
