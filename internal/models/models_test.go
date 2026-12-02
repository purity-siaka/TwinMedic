package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPatientValidate(t *testing.T) {
	tests := []struct {
		name    string
		patient Patient
		wantErr bool
	}{
		{name: "valid patient", patient: Patient{FirstName: "Ada", LastName: "Lovelace", Gender: "prefer_not_to_say"}},
		{name: "missing name", patient: Patient{FirstName: "Ada"}, wantErr: true},
		{name: "invalid gender", patient: Patient{FirstName: "Ada", LastName: "Lovelace", Gender: "unknown"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.patient.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAppointmentValidate(t *testing.T) {
	startsAt := time.Now()
	tests := []struct {
		name        string
		appointment Appointment
		wantErr     bool
		wantStatus  string
	}{
		{name: "defaults to scheduled", appointment: Appointment{PatientID: 1, StartsAt: startsAt, DurationMinutes: 30}, wantStatus: "scheduled"},
		{name: "rejects short duration", appointment: Appointment{PatientID: 1, StartsAt: startsAt, DurationMinutes: 5}, wantErr: true},
		{name: "rejects invalid status", appointment: Appointment{PatientID: 1, StartsAt: startsAt, DurationMinutes: 30, Status: "unknown"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.appointment.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.appointment.Status != tt.wantStatus {
				t.Fatalf("status = %q, want %q", tt.appointment.Status, tt.wantStatus)
			}
		})
	}
}

func TestInvoiceValidate(t *testing.T) {
	invoice := Invoice{PatientID: 2, Description: " Consultation ", AmountCents: 5000}
	if err := invoice.Validate(); err != nil {
		t.Fatalf("valid invoice rejected: %v", err)
	}
	if invoice.Description != "Consultation" || invoice.Status != "pending" {
		t.Fatalf("invoice defaults/normalization not applied: %+v", invoice)
	}
	invoice.AmountCents = 0
	if err := invoice.Validate(); err == nil || !strings.Contains(err.Error(), "greater than zero") {
		t.Fatalf("zero amount error = %v, want positive-amount validation", err)
	}
}

func TestUserPasswordAndSerialization(t *testing.T) {
	user := User{Name: "Twin Gates Admin", Email: "admin@example.test", Role: "admin"}
	if err := user.SetPassword("a-strong-password"); err != nil {
		t.Fatalf("SetPassword() error = %v", err)
	}
	if !user.CheckPassword("a-strong-password") || user.CheckPassword("wrong-password") {
		t.Fatal("password verification did not distinguish the correct password")
	}
	encoded, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if strings.Contains(string(encoded), user.PasswordHash) || strings.Contains(string(encoded), "PasswordHash") {
		t.Fatal("serialized user exposed its password hash")
	}
}
