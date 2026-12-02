package models

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name         string `gorm:"size:120;not null"`
	Email        string `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string `json:"-" gorm:"not null"`
	Role         string `gorm:"size:24;not null;index"`
	Active       bool   `gorm:"not null;default:true"`
}

func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

type Patient struct {
	gorm.Model
	MedicalRecordNo string     `json:"medicalRecordNo" gorm:"size:24;uniqueIndex;not null"`
	FirstName       string     `json:"firstName" gorm:"size:80;not null"`
	LastName        string     `json:"lastName" gorm:"size:80;not null"`
	DateOfBirth     *time.Time `json:"dateOfBirth"`
	Gender          string     `json:"gender" gorm:"size:24"`
	Phone           string     `json:"phone" gorm:"size:40"`
	Email           string     `json:"email" gorm:"size:255"`
	Address         string     `json:"address" gorm:"size:300"`
}

func (p *Patient) BeforeCreate(_ *gorm.DB) error {
	if p.MedicalRecordNo == "" {
		random := make([]byte, 6)
		if _, err := rand.Read(random); err != nil {
			return fmt.Errorf("generate medical record number: %w", err)
		}
		p.MedicalRecordNo = fmt.Sprintf("TG-%s-%s", time.Now().UTC().Format("060102"), strings.ToUpper(hex.EncodeToString(random)))
	}
	return nil
}

func (p *Patient) Validate() error {
	p.FirstName, p.LastName = strings.TrimSpace(p.FirstName), strings.TrimSpace(p.LastName)
	if p.FirstName == "" || p.LastName == "" {
		return errors.New("first name and last name are required")
	}
	if p.Gender != "" && p.Gender != "female" && p.Gender != "male" && p.Gender != "other" && p.Gender != "prefer_not_to_say" {
		return errors.New("gender must be female, male, other or prefer_not_to_say")
	}
	return nil
}

type Appointment struct {
	gorm.Model
	PatientID       uint      `json:"patientId" gorm:"not null;index"`
	Patient         Patient   `json:"patient,omitempty"`
	ClinicianID     *uint     `json:"clinicianId"`
	Clinician       *User     `json:"clinician,omitempty" gorm:"foreignKey:ClinicianID"`
	StartsAt        time.Time `json:"startsAt" gorm:"not null;index"`
	DurationMinutes int       `json:"durationMinutes" gorm:"not null;default:30"`
	Reason          string    `json:"reason" gorm:"size:240"`
	Status          string    `json:"status" gorm:"size:24;not null;default:scheduled;index"`
}

func (a *Appointment) Validate() error {
	if a.PatientID == 0 {
		return errors.New("a patient is required")
	}
	if a.StartsAt.IsZero() {
		return errors.New("appointment date and time are required")
	}
	if a.DurationMinutes < 10 || a.DurationMinutes > 240 {
		return errors.New("appointment duration must be between 10 and 240 minutes")
	}
	if a.Status == "" {
		a.Status = "scheduled"
	}
	if a.Status != "scheduled" && a.Status != "checked_in" && a.Status != "completed" && a.Status != "cancelled" {
		return errors.New("status must be scheduled, checked_in, completed or cancelled")
	}
	return nil
}

type Invoice struct {
	gorm.Model
	PatientID   uint      `json:"patientId" gorm:"not null;index"`
	Patient     Patient   `json:"patient,omitempty"`
	Description string    `json:"description" gorm:"size:240;not null"`
	AmountCents int64     `json:"amountCents" gorm:"not null"`
	Status      string    `json:"status" gorm:"size:24;not null;default:pending;index"`
	DueDate     time.Time `json:"dueDate"`
}

func (i *Invoice) Validate() error {
	i.Description = strings.TrimSpace(i.Description)
	if i.PatientID == 0 {
		return errors.New("a patient is required")
	}
	if i.Description == "" {
		return errors.New("invoice description is required")
	}
	if i.AmountCents <= 0 {
		return errors.New("invoice amount must be greater than zero")
	}
	if i.Status == "" {
		i.Status = "pending"
	}
	if i.Status != "pending" && i.Status != "paid" && i.Status != "overdue" {
		return errors.New("status must be pending, paid or overdue")
	}
	return nil
}
