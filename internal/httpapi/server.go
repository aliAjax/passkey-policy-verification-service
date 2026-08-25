package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/example/webauthn-verification-service/internal/assertion"
	"github.com/example/webauthn-verification-service/internal/audit"
	"github.com/example/webauthn-verification-service/internal/credential"
	"github.com/example/webauthn-verification-service/internal/platform"
	"github.com/example/webauthn-verification-service/internal/registration"
	"github.com/example/webauthn-verification-service/internal/risk"
	"github.com/example/webauthn-verification-service/internal/rp"
	"github.com/example/webauthn-verification-service/internal/session"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	rp             *rp.Service
	reg            *registration.Service
	authn          *assertion.Service
	credentials    credential.Repository
	risks          *risk.Service
	sessions       *session.Service
	audits         *audit.Service
	log            *slog.Logger
	started        time.Time
	credentialView []credential.Credential
}

func NewServer(r *rp.Service, reg *registration.Service, a *assertion.Service, cr credential.Repository, rs *risk.Service, se *session.Service, au *audit.Service, log *slog.Logger) *Server {
	return &Server{rp: r, reg: reg, authn: a, credentials: cr, risks: rs, sessions: se, audits: au, log: log, started: time.Now()}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/metrics", s.metrics)
	mux.HandleFunc("/v1/rp-configs", s.rpConfigs)
	mux.HandleFunc("/v1/registration/options", s.registrationOptions)
	mux.HandleFunc("/v1/registration/verify", s.registrationVerify)
	mux.HandleFunc("/v1/authentication/options", s.authenticationOptions)
	mux.HandleFunc("/v1/authentication/verify", s.authenticationVerify)
	mux.HandleFunc("/v1/users/", s.userCredentials)
	mux.HandleFunc("/v1/credentials/", s.credentialAction)
	mux.HandleFunc("/v1/audit-events", s.auditEvents)
	mux.Handle("/", consoleHandler())
	return Recover(JSON(mux))
}
func decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "uptime": time.Since(s.started).String()})
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "webauthn_uptime_seconds %f\n", time.Since(s.started).Seconds())
}

type rpRequest struct {
	TenantID    string   `json:"tenant_id"`
	RPID        string   `json:"rp_id"`
	Origins     []string `json:"origins"`
	DisplayName string   `json:"display_name"`
}

func (s *Server) rpConfigs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, platform.ErrInvalid, http.StatusMethodNotAllowed)
		return
	}
	var in rpRequest
	if err := decode(r, &in); err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	out, err := s.rp.Create(r.Context(), rp.Config{TenantID: in.TenantID, RPID: in.RPID, Origins: in.Origins, DisplayName: in.DisplayName})
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

type optionsRequest struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	RPID     string `json:"rp_id"`
}

func (s *Server) registrationOptions(w http.ResponseWriter, r *http.Request) {
	var in optionsRequest
	if err := decode(r, &in); err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	c, err := s.reg.Options(r.Context(), in.TenantID, in.UserID, in.UserName, in.RPID)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": c.Value, "rp": map[string]string{"id": c.RPId}, "expires_at": c.ExpiresAt})
}

type verifyRegistrationRequest struct {
	TenantID     string `json:"tenant_id"`
	UserID       string `json:"user_id"`
	Challenge    string `json:"challenge"`
	Origin       string `json:"origin"`
	CredentialID string `json:"credential_id"`
	PublicKey    string `json:"public_key"`
	DeviceName   string `json:"device_name"`
}

func (s *Server) registrationVerify(w http.ResponseWriter, r *http.Request) {
	var in verifyRegistrationRequest
	if err := decode(r, &in); err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	c, err := s.reg.Verify(r.Context(), in.TenantID, in.UserID, in.Challenge, in.Origin, in.CredentialID, in.PublicKey, in.DeviceName)
	s.audits.Record(r.Context(), audit.Event{TenantID: in.TenantID, UserID: in.UserID, Kind: "registration", Success: err == nil, Reason: reason(err)})
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	c.PublicKey = nil
	writeJSON(w, http.StatusCreated, map[string]any{"credential": c})
}
func reason(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
func (s *Server) authenticationOptions(w http.ResponseWriter, r *http.Request) {
	var in optionsRequest
	if err := decode(r, &in); err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	c, err := s.authn.Options(r.Context(), in.TenantID, in.UserID, in.RPID)
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"challenge": c.Value, "rp_id": c.RPId, "expires_at": c.ExpiresAt})
}

type verifyAuthenticationRequest struct {
	TenantID          string `json:"tenant_id"`
	UserID            string `json:"user_id"`
	Challenge         string `json:"challenge"`
	CredentialID      string `json:"credential_id"`
	ClientData        string `json:"client_data"`
	AuthenticatorData string `json:"authenticator_data"`
	Signature         string `json:"signature"`
	IP                string `json:"ip"`
	UserAgent         string `json:"user_agent"`
}

func (s *Server) authenticationVerify(w http.ResponseWriter, r *http.Request) {
	var in verifyAuthenticationRequest
	if err := decode(r, &in); err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	c, err := s.authn.Verify(r.Context(), in.TenantID, in.UserID, in.Challenge, in.CredentialID, in.ClientData, in.AuthenticatorData, in.Signature)
	s.risks.Record(r.Context(), in.TenantID, in.UserID, in.IP, in.UserAgent, "unknown", riskScore(err))
	s.audits.Record(r.Context(), audit.Event{TenantID: in.TenantID, UserID: in.UserID, Kind: "authentication", Success: err == nil, Reason: reason(err)})
	if err != nil {
		writeError(w, err, http.StatusUnauthorized)
		return
	}
	token, _ := s.sessions.Issue(r.Context(), in.TenantID, in.UserID)
	c.PublicKey = nil
	writeJSON(w, http.StatusOK, map[string]any{"credential": c, "session": token})
}
func riskScore(err error) int {
	if err != nil {
		return 80
	}
	return 5
}
func (s *Server) userCredentials(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeError(w, platform.ErrInvalid, http.StatusBadRequest)
		return
	}
	list, err := s.credentials.ListByUser(r.Context(), parts[2], parts[3])
	if err != nil {
		writeError(w, err, http.StatusBadRequest)
		return
	}
	s.credentialView = list
	writeJSON(w, http.StatusOK, map[string]any{"items": s.credentialView})
}
func (s *Server) credentialAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 || r.Method != "POST" || parts[4] != "revoke" {
		writeError(w, platform.ErrInvalid, http.StatusBadRequest)
		return
	}
	c, err := s.credentials.Get(r.Context(), parts[2], parts[3])
	if err != nil {
		writeError(w, err, http.StatusNotFound)
		return
	}
	c.Revoked = true
	if err := s.credentials.Update(r.Context(), c); err != nil {
		writeError(w, err, http.StatusInternalServerError)
		return
	}
	s.audits.Record(r.Context(), audit.Event{TenantID: c.TenantID, UserID: c.UserID, Kind: "credential_revoked", Success: true})
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
func (s *Server) auditEvents(w http.ResponseWriter, r *http.Request) {
	tenant := r.URL.Query().Get("tenant_id")
	writeJSON(w, http.StatusOK, map[string]any{"items": s.audits.List(r.Context(), tenant)})
}
