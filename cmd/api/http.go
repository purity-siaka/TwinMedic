package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
	"twinmedic/internal/config"
	"twinmedic/internal/models"
)

type API struct {
	db  *gorm.DB
	cfg config.Config
}

type contextKey string

const userContextKey contextKey = "user"

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewAPI(db *gorm.DB, cfg config.Config) *API {
	return &API{db: db, cfg: cfg}
}

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.Handle("POST /api/auth/logout", a.auth(http.HandlerFunc(a.logout)))
	mux.Handle("GET /api/auth/me", a.auth(http.HandlerFunc(a.me)))
	mux.Handle("GET /api/dashboard", a.auth(http.HandlerFunc(a.dashboard)))

	mux.Handle("GET /api/patients", a.auth(http.HandlerFunc(a.listPatients)))
	mux.Handle("POST /api/patients", a.auth(http.HandlerFunc(a.createPatient)))
	mux.Handle("GET /api/patients/{id}", a.auth(http.HandlerFunc(a.getPatient)))
	mux.Handle("PUT /api/patients/{id}", a.auth(http.HandlerFunc(a.updatePatient)))
	mux.Handle("DELETE /api/patients/{id}", a.auth(a.roles("admin", "receptionist")(http.HandlerFunc(a.deletePatient))))

	mux.Handle("GET /api/appointments", a.auth(http.HandlerFunc(a.listAppointments)))
	mux.Handle("POST /api/appointments", a.auth(http.HandlerFunc(a.createAppointment)))
	mux.Handle("PUT /api/appointments/{id}", a.auth(http.HandlerFunc(a.updateAppointment)))
	mux.Handle("DELETE /api/appointments/{id}", a.auth(a.roles("admin", "receptionist")(http.HandlerFunc(a.deleteAppointment))))

	mux.Handle("GET /api/invoices", a.auth(http.HandlerFunc(a.listInvoices)))
	mux.Handle("POST /api/invoices", a.auth(a.roles("admin", "receptionist", "finance")(http.HandlerFunc(a.createInvoice))))
	mux.Handle("PUT /api/invoices/{id}", a.auth(a.roles("admin", "receptionist", "finance")(http.HandlerFunc(a.updateInvoice))))

	mux.Handle("GET /api/staff", a.auth(http.HandlerFunc(a.listStaff)))
	mux.Handle("POST /api/staff", a.auth(a.roles("admin")(http.HandlerFunc(a.createStaff))))
	mux.Handle("DELETE /api/staff/{id}", a.auth(a.roles("admin")(http.HandlerFunc(a.deleteStaff))))
	return securityHeaders(mux)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	var user models.User
	err := a.db.WithContext(r.Context()).Where("email = ?", strings.ToLower(strings.TrimSpace(input.Email))).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && (!user.Active || !user.CheckPassword(input.Password)) {
		writeError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	if err != nil {
		serverError(w, "find user during sign in", err)
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	signed, err := token.SignedString([]byte(a.cfg.JWTSecret))
	if err != nil {
		log.Printf("create auth token: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not sign in")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "twinmedic_session", Value: signed, Path: "/", HttpOnly: true,
		Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: 8 * 60 * 60,
	})
	writeJSON(w, http.StatusOK, userResponse(&user))
}

func (a *API) logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: "twinmedic_session", Value: "", Path: "/", HttpOnly: true,
		Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userContextKey).(*models.User)
	writeJSON(w, http.StatusOK, userResponse(user))
}

func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("twinmedic_session")
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Sign in required")
			return
		}
		parsed, err := jwt.ParseWithClaims(cookie.Value, &claims{}, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(a.cfg.JWTSecret), nil
		})
		if err != nil || !parsed.Valid {
			writeError(w, http.StatusUnauthorized, "Session expired; sign in again")
			return
		}
		tokenClaims, ok := parsed.Claims.(*claims)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Invalid session")
			return
		}
		id, err := strconv.ParseUint(tokenClaims.Subject, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid session")
			return
		}
		var user models.User
		if err := a.db.WithContext(r.Context()).First(&user, id).Error; errors.Is(err, gorm.ErrRecordNotFound) || err == nil && !user.Active {
			writeError(w, http.StatusUnauthorized, "Invalid session")
			return
		} else if err != nil {
			serverError(w, "load user session", err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, &user)))
	})
}

func (a *API) roles(allowed ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := r.Context().Value(userContextKey).(*models.User)
			for _, role := range allowed {
				if user.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeError(w, http.StatusForbidden, "You do not have permission to perform this action")
		})
	}
}

func (a *API) listPatients(w http.ResponseWriter, r *http.Request) {
	var patients []models.Patient
	query := a.db.WithContext(r.Context()).Order("created_at DESC")
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		like := "%" + strings.ReplaceAll(search, "%", "\\%") + "%"
		query = query.Where("first_name ILIKE ? OR last_name ILIKE ? OR phone ILIKE ? OR medical_record_no ILIKE ?", like, like, like, like)
	}
	if err := query.Find(&patients).Error; err != nil {
		serverError(w, "list patients", err)
		return
	}
	writeJSON(w, http.StatusOK, patients)
}

func (a *API) createPatient(w http.ResponseWriter, r *http.Request) {
	var patient models.Patient
	if !decodeJSON(w, r, &patient) {
		return
	}
	if err := patient.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.db.WithContext(r.Context()).Create(&patient).Error; err != nil {
		serverError(w, "create patient", err)
		return
	}
	writeJSON(w, http.StatusCreated, patient)
}

func (a *API) getPatient(w http.ResponseWriter, r *http.Request) {
	var patient models.Patient
	if err := a.db.WithContext(r.Context()).First(&patient, r.PathValue("id")).Error; err != nil {
		notFoundOrError(w, "get patient", err)
		return
	}
	writeJSON(w, http.StatusOK, patient)
}

func (a *API) updatePatient(w http.ResponseWriter, r *http.Request) {
	var patient models.Patient
	if err := a.db.WithContext(r.Context()).First(&patient, r.PathValue("id")).Error; err != nil {
		notFoundOrError(w, "load patient for update", err)
		return
	}
	var input models.Patient
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	patient.FirstName, patient.LastName = input.FirstName, input.LastName
	patient.DateOfBirth, patient.Gender = input.DateOfBirth, input.Gender
	patient.Phone, patient.Email, patient.Address = input.Phone, input.Email, input.Address
	if err := a.db.WithContext(r.Context()).Save(&patient).Error; err != nil {
		serverError(w, "update patient", err)
		return
	}
	writeJSON(w, http.StatusOK, patient)
}

func (a *API) deletePatient(w http.ResponseWriter, r *http.Request) {
	result := a.db.WithContext(r.Context()).Delete(&models.Patient{}, r.PathValue("id"))
	if result.Error != nil {
		serverError(w, "delete patient", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "Patient not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listAppointments(w http.ResponseWriter, r *http.Request) {
	var appointments []models.Appointment
	query := a.db.WithContext(r.Context()).Preload("Patient").Preload("Clinician").Order("starts_at ASC")
	if day := r.URL.Query().Get("day"); day != "" {
		parsed, err := time.Parse("2006-01-02", day)
		if err != nil {
			writeError(w, http.StatusBadRequest, "day must use YYYY-MM-DD format")
			return
		}
		query = query.Where("starts_at >= ? AND starts_at < ?", parsed, parsed.AddDate(0, 0, 1))
	}
	if err := query.Find(&appointments).Error; err != nil {
		serverError(w, "list appointments", err)
		return
	}
	writeJSON(w, http.StatusOK, appointments)
}

func (a *API) createAppointment(w http.ResponseWriter, r *http.Request) {
	var appointment models.Appointment
	if !decodeJSON(w, r, &appointment) {
		return
	}
	if err := appointment.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !a.validateAppointmentReferences(w, r, &appointment) {
		return
	}
	if err := a.db.WithContext(r.Context()).Create(&appointment).Error; err != nil {
		serverError(w, "create appointment", err)
		return
	}
	if err := a.db.WithContext(r.Context()).Preload("Patient").Preload("Clinician").First(&appointment, appointment.ID).Error; err != nil {
		serverError(w, "load created appointment", err)
		return
	}
	writeJSON(w, http.StatusCreated, appointment)
}

func (a *API) updateAppointment(w http.ResponseWriter, r *http.Request) {
	var appointment models.Appointment
	if err := a.db.WithContext(r.Context()).First(&appointment, r.PathValue("id")).Error; err != nil {
		notFoundOrError(w, "load appointment for update", err)
		return
	}
	var input models.Appointment
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !a.validateAppointmentReferences(w, r, &input) {
		return
	}
	appointment.PatientID, appointment.ClinicianID = input.PatientID, input.ClinicianID
	appointment.StartsAt, appointment.DurationMinutes = input.StartsAt, input.DurationMinutes
	appointment.Reason, appointment.Status = input.Reason, input.Status
	if err := a.db.WithContext(r.Context()).Save(&appointment).Error; err != nil {
		serverError(w, "update appointment", err)
		return
	}
	if err := a.db.WithContext(r.Context()).Preload("Patient").Preload("Clinician").First(&appointment, appointment.ID).Error; err != nil {
		serverError(w, "load updated appointment", err)
		return
	}
	writeJSON(w, http.StatusOK, appointment)
}

func (a *API) deleteAppointment(w http.ResponseWriter, r *http.Request) {
	result := a.db.WithContext(r.Context()).Delete(&models.Appointment{}, r.PathValue("id"))
	if result.Error != nil {
		serverError(w, "delete appointment", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "Appointment not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listInvoices(w http.ResponseWriter, r *http.Request) {
	var invoices []models.Invoice
	if err := a.db.WithContext(r.Context()).Preload("Patient").Order("created_at DESC").Find(&invoices).Error; err != nil {
		serverError(w, "list invoices", err)
		return
	}
	writeJSON(w, http.StatusOK, invoices)
}

func (a *API) createInvoice(w http.ResponseWriter, r *http.Request) {
	var invoice models.Invoice
	if !decodeJSON(w, r, &invoice) {
		return
	}
	if err := invoice.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !a.validatePatientReference(w, r, invoice.PatientID, "invoice") {
		return
	}
	if err := a.db.WithContext(r.Context()).Create(&invoice).Error; err != nil {
		serverError(w, "create invoice", err)
		return
	}
	if err := a.db.WithContext(r.Context()).Preload("Patient").First(&invoice, invoice.ID).Error; err != nil {
		serverError(w, "load created invoice", err)
		return
	}
	writeJSON(w, http.StatusCreated, invoice)
}

func (a *API) updateInvoice(w http.ResponseWriter, r *http.Request) {
	var invoice models.Invoice
	if err := a.db.WithContext(r.Context()).First(&invoice, r.PathValue("id")).Error; err != nil {
		notFoundOrError(w, "load invoice for update", err)
		return
	}
	var input models.Invoice
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !a.validatePatientReference(w, r, input.PatientID, "invoice") {
		return
	}
	invoice.PatientID, invoice.Description = input.PatientID, input.Description
	invoice.AmountCents, invoice.Status, invoice.DueDate = input.AmountCents, input.Status, input.DueDate
	if err := a.db.WithContext(r.Context()).Save(&invoice).Error; err != nil {
		serverError(w, "update invoice", err)
		return
	}
	if err := a.db.WithContext(r.Context()).Preload("Patient").First(&invoice, invoice.ID).Error; err != nil {
		serverError(w, "load updated invoice", err)
		return
	}
	writeJSON(w, http.StatusOK, invoice)
}

func (a *API) listStaff(w http.ResponseWriter, r *http.Request) {
	var users []models.User
	if err := a.db.WithContext(r.Context()).Where("active = ?", true).Order("name ASC").Find(&users).Error; err != nil {
		serverError(w, "list staff", err)
		return
	}
	response := make([]map[string]any, 0, len(users))
	for i := range users {
		response = append(response, userResponse(&users[i]))
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *API) createStaff(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Name, input.Email = strings.TrimSpace(input.Name), strings.ToLower(strings.TrimSpace(input.Email))
	if input.Name == "" || !strings.Contains(input.Email, "@") || len(input.Password) < 12 || len(input.Password) > 72 {
		writeError(w, http.StatusBadRequest, "Name, valid email and a password of 12 to 72 bytes are required")
		return
	}
	if input.Role != "admin" && input.Role != "doctor" && input.Role != "nurse" && input.Role != "receptionist" && input.Role != "finance" {
		writeError(w, http.StatusBadRequest, "Role must be admin, doctor, nurse, receptionist or finance")
		return
	}
	var existing models.User
	err := a.db.WithContext(r.Context()).Where("email = ?", input.Email).First(&existing).Error
	if err == nil {
		writeError(w, http.StatusConflict, "A staff member with this email already exists")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		serverError(w, "check existing staff email", err)
		return
	}
	user := models.User{Name: input.Name, Email: input.Email, Role: input.Role, Active: true}
	if err := user.SetPassword(input.Password); err != nil {
		serverError(w, "hash staff password", err)
		return
	}
	if err := a.db.WithContext(r.Context()).Create(&user).Error; err != nil {
		serverError(w, "create staff member", err)
		return
	}
	writeJSON(w, http.StatusCreated, userResponse(&user))
}

func (a *API) deleteStaff(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}

	currentUser := r.Context().Value(userContextKey).(*models.User)
	if id == uint64(currentUser.ID) {
		writeError(w, http.StatusBadRequest, "You cannot delete your own account")
		return
	}

	var staff models.User
	if err := a.db.WithContext(r.Context()).Where("active = ?", true).First(&staff, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "Staff member not found")
		return
	} else if err != nil {
		serverError(w, "find staff member", err)
		return
	}

	if staff.Role == "admin" {
		var activeAdminCount int64
		if err := a.db.WithContext(r.Context()).Model(&models.User{}).Where("active = ? AND role = ?", true, "admin").Count(&activeAdminCount).Error; err != nil {
			serverError(w, "count active administrators", err)
			return
		}
		if activeAdminCount <= 1 {
			writeError(w, http.StatusBadRequest, "The last active administrator cannot be deleted")
			return
		}
	}

	if err := a.db.WithContext(r.Context()).Model(&staff).Update("active", false).Error; err != nil {
		serverError(w, "delete staff member", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) dashboard(w http.ResponseWriter, r *http.Request) {
	db := a.db.WithContext(r.Context())
	var patientCount, staffCount, appointmentCount, pendingInvoices int64
	today := time.Now().UTC()
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	tomorrow := todayStart.AddDate(0, 0, 1)
	var dueCents int64
	results := []error{
		db.Model(&models.Patient{}).Count(&patientCount).Error,
		db.Model(&models.User{}).Where("active = ?", true).Count(&staffCount).Error,
		db.Model(&models.Appointment{}).Where("starts_at >= ? AND starts_at < ? AND status <> ?", todayStart, tomorrow, "cancelled").Count(&appointmentCount).Error,
		db.Model(&models.Invoice{}).Where("status = ?", "pending").Count(&pendingInvoices).Error,
		db.Model(&models.Invoice{}).Where("status = ?", "pending").Select("COALESCE(SUM(amount_cents), 0)").Scan(&dueCents).Error,
	}
	for _, err := range results {
		if err != nil {
			serverError(w, "load dashboard", err)
			return
		}
	}
	var appointments []models.Appointment
	if err := db.Preload("Patient").Preload("Clinician").Where("starts_at >= ? AND starts_at < ?", todayStart, tomorrow).Order("starts_at ASC").Limit(6).Find(&appointments).Error; err != nil {
		serverError(w, "load dashboard appointments", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"patients": patientCount, "staff": staffCount, "todayAppointments": appointmentCount,
		"pendingInvoices": pendingInvoices, "outstandingCents": dueCents, "upcomingAppointments": appointments,
	})
}

func (a *API) validateAppointmentReferences(w http.ResponseWriter, r *http.Request, appointment *models.Appointment) bool {
	if !a.validatePatientReference(w, r, appointment.PatientID, "appointment") {
		return false
	}
	if appointment.ClinicianID == nil {
		return true
	}
	var clinician models.User
	err := a.db.WithContext(r.Context()).Where("id = ? AND active = ? AND role IN ?", *appointment.ClinicianID, true, []string{"doctor", "nurse"}).First(&clinician).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusBadRequest, "Selected care team member is unavailable")
		return false
	}
	if err != nil {
		serverError(w, "validate appointment clinician", err)
		return false
	}
	return true
}

func (a *API) validatePatientReference(w http.ResponseWriter, r *http.Request, patientID uint, operation string) bool {
	var patient models.Patient
	err := a.db.WithContext(r.Context()).First(&patient, patientID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusBadRequest, "Selected patient was not found")
		return false
	}
	if err != nil {
		serverError(w, "validate "+operation+" patient", err)
		return false
	}
	return true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON request body")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "Request body must contain a single JSON value")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func serverError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, http.StatusInternalServerError, "The request could not be completed")
}

func notFoundOrError(w http.ResponseWriter, operation string, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "Record not found")
		return
	}
	serverError(w, operation, err)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func userResponse(user *models.User) map[string]any {
	return map[string]any{"id": user.ID, "name": user.Name, "email": user.Email, "role": user.Role}
}
