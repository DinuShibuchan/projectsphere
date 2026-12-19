package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/beinex/projectsphere/backend/ent"
	"github.com/beinex/projectsphere/backend/ent/enttest"
	"github.com/beinex/projectsphere/backend/ent/tenant"
	"github.com/beinex/projectsphere/backend/internal/config"
	"github.com/beinex/projectsphere/backend/internal/database"
	"github.com/beinex/projectsphere/backend/internal/router"
	_ "github.com/mattn/go-sqlite3"
)

type envelope struct {
	Data json.RawMessage `json:"data"`
	Meta json.RawMessage `json:"meta"`
}

func setupTestServer(t *testing.T) (*ent.Client, http.Handler, *config.Config) {
	t.Helper()
	client := enttest.Open(t, "sqlite3", "file:ent_"+t.Name()+"?mode=memory&cache=shared&_fk=1")
	t.Cleanup(func() { _ = client.Close() })

	tmpDir := t.TempDir()
	cfg := &config.Config{
		Port:                "8080",
		JWTSecret:           "integration-test-secret-key",
		JWTExpiryHours:      24,
		UploadDir:           tmpDir,
		MaxUploadBytes:      5 * 1024 * 1024,
		CORSOrigins:         []string{"http://localhost:4200"},
		SeedSuperAdminEmail: "super@projectsphere.test",
		SeedSuperAdminPass:  "SuperPass@123",
		SeedSuperAdminName:  "Super Admin",
		GinMode:             "test",
	}

	if err := database.SeedSuperAdmin(context.Background(), client, cfg); err != nil {
		t.Fatalf("seed super admin failed: %v", err)
	}

	engine := router.Setup(client, nil, cfg)
	return client, engine, cfg
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode json: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func loginUser(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	rec := doJSON(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email":    email,
		"password": password,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s failed with %d: %s", email, rec.Code, rec.Body.String())
	}
	var env struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal login: %v", err)
	}
	return env.Data.Token
}

func TestHealthEndpoint(t *testing.T) {
	_, h, _ := setupTestServer(t)
	rec := doJSON(t, h, http.MethodGet, "/health", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestMultiTenantIsolationRBACAndE2EWorkflow(t *testing.T) {
	client, h, cfg := setupTestServer(t)

	// 1. Unauthenticated request must return 401
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/projects", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated request, got %d", rec.Code)
	}

	// 2. Super Admin login & tenant creation (Tenant A and Tenant B)
	superTok := loginUser(t, h, cfg.SeedSuperAdminEmail, cfg.SeedSuperAdminPass)

	// Super Admin must NOT access tenant business routes
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/projects", superTok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when SUPER_ADMIN accesses tenant projects, got %d", rec.Code)
	}

	recA := doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name":           "Alpha Corp",
		"slug":           "alphacorp",
		"contact_email":  "contact@alpha.test",
		"admin_name":     "Alice Admin",
		"admin_email":    "alice@alpha.test",
		"admin_password": "Password@123",
	})
	if recA.Code != http.StatusCreated {
		t.Fatalf("create tenant A failed: %d %s", recA.Code, recA.Body.String())
	}
	var tenantAResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recA.Body.Bytes(), &tenantAResp)

	// Transaction rollback check: duplicate admin email must NOT leave an orphaned tenant
	recDup := doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name":           "Orphan Corp",
		"slug":           "orphancorp",
		"contact_email":  "contact@orphan.test",
		"admin_name":     "Dup Admin",
		"admin_email":    "alice@alpha.test",
		"admin_password": "Password@123",
	})
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 conflict on duplicate admin email, got %d", recDup.Code)
	}
	orphanExists, _ := client.Tenant.Query().Where(tenant.SlugEQ("orphancorp")).Exist(context.Background())
	if orphanExists {
		t.Fatal("expected orphaned tenant to be rolled back")
	}

	recB := doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name":           "Beta Corp",
		"slug":           "betacorp",
		"contact_email":  "contact@beta.test",
		"admin_name":     "Bob Admin",
		"admin_email":    "bob@beta.test",
		"admin_password": "Password@123",
	})
	if recB.Code != http.StatusCreated {
		t.Fatalf("create tenant B failed: %d %s", recB.Code, recB.Body.String())
	}

	// 3. Org Admin A creates Project Manager and Team Member
	aliceTok := loginUser(t, h, "alice@alpha.test", "Password@123")
	bobTok := loginUser(t, h, "bob@beta.test", "Password@123")

	recPM := doJSON(t, h, http.MethodPost, "/api/v1/users", aliceTok, map[string]string{
		"full_name": "Paula Manager",
		"email":     "paula@alpha.test",
		"password":  "Password@123",
		"role":      "PROJECT_MANAGER",
	})
	if recPM.Code != http.StatusCreated {
		t.Fatalf("create PM failed: %d %s", recPM.Code, recPM.Body.String())
	}

	recTM := doJSON(t, h, http.MethodPost, "/api/v1/users", aliceTok, map[string]string{
		"full_name": "Tim Member",
		"email":     "tim@alpha.test",
		"password":  "Password@123",
		"role":      "TEAM_MEMBER",
	})
	if recTM.Code != http.StatusCreated {
		t.Fatalf("create TM failed: %d %s", recTM.Code, recTM.Body.String())
	}
	var tmResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recTM.Body.Bytes(), &tmResp)

	paulaTok := loginUser(t, h, "paula@alpha.test", "Password@123")
	timTok := loginUser(t, h, "tim@alpha.test", "Password@123")

	// 4. RBAC: TEAM_MEMBER cannot create projects or users
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/projects", timTok, map[string]string{"name": "Hack"}); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when TEAM_MEMBER creates project, got %d", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/v1/users", timTok, map[string]string{
		"full_name": "X", "email": "x@alpha.test", "password": "Password@123", "role": "ORG_ADMIN",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when TEAM_MEMBER creates user, got %d", rec.Code)
	}

	// 5. PM creates project with Tim as member, then creates & assigns a task to Tim
	recProj := doJSON(t, h, http.MethodPost, "/api/v1/projects", paulaTok, map[string]any{
		"name":       "Q1 Cloud Migration",
		"status":     "ACTIVE",
		"priority":   "HIGH",
		"member_ids": []string{tmResp.Data.ID},
	})
	if recProj.Code != http.StatusCreated {
		t.Fatalf("create project failed: %d %s", recProj.Code, recProj.Body.String())
	}
	var projResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recProj.Body.Bytes(), &projResp)

	recTask := doJSON(t, h, http.MethodPost, "/api/v1/projects/"+projResp.Data.ID+"/tasks", paulaTok, map[string]any{
		"title":       "Configure PostgreSQL Backups",
		"priority":    "CRITICAL",
		"assignee_id": tmResp.Data.ID,
	})
	if recTask.Code != http.StatusCreated {
		t.Fatalf("create task failed: %d %s", recTask.Code, recTask.Body.String())
	}
	var taskResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recTask.Body.Bytes(), &taskResp)

	// 6. Cross-tenant isolation: Beta Corp admin cannot read Alpha Corp's project or task
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/projects/"+projResp.Data.ID, bobTok, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant project read, got %d", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/tasks/"+taskResp.Data.ID, bobTok, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant task read, got %d", rec.Code)
	}

	// 7. Tim updates task status & posts a comment, then checks notifications
	if rec := doJSON(t, h, http.MethodPatch, "/api/v1/tasks/"+taskResp.Data.ID+"/status", timTok, map[string]string{
		"status": "IN_PROGRESS",
	}); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for assignee status update, got %d: %s", rec.Code, rec.Body.String())
	}

	if rec := doJSON(t, h, http.MethodPost, "/api/v1/tasks/"+taskResp.Data.ID+"/comments", timTok, map[string]string{
		"body": "Automated backup verification started.",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for task comment, got %d: %s", rec.Code, rec.Body.String())
	}

	recNotifs := doJSON(t, h, http.MethodGet, "/api/v1/notifications", timTok, nil)
	if recNotifs.Code != http.StatusOK {
		t.Fatalf("expected 200 for notifications, got %d", recNotifs.Code)
	}
	var notifEnv struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recNotifs.Body.Bytes(), &notifEnv)
	if len(notifEnv.Data) == 0 {
		t.Fatal("expected at least 1 notification for assigned task")
	}

	// 8. Tenant suspension: Super Admin suspends Tenant A -> existing JWTs are blocked
	if rec := doJSON(t, h, http.MethodPatch, "/api/v1/admin/tenants/"+tenantAResp.Data.ID+"/status", superTok, map[string]string{
		"status": "SUSPENDED",
	}); rec.Code != http.StatusOK {
		t.Fatalf("suspend tenant failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/v1/projects", aliceTok, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for suspended tenant token, got %d", rec.Code)
	}

	_ = os.Setenv("UNUSED", "")
}

func TestTaskAttachmentUploadAndDownloadSecurity(t *testing.T) {
	_, h, cfg := setupTestServer(t)
	superTok := loginUser(t, h, cfg.SeedSuperAdminEmail, cfg.SeedSuperAdminPass)

	// Create Tenant A & Tenant B
	_ = doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name": "Alpha", "slug": "alphafile", "contact_email": "c@a.test",
		"admin_name": "Alice", "admin_email": "alice@file.test", "admin_password": "Password@123",
	})
	_ = doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name": "Beta", "slug": "betafile", "contact_email": "c@b.test",
		"admin_name": "Bob", "admin_email": "bob@file.test", "admin_password": "Password@123",
	})

	aliceTok := loginUser(t, h, "alice@file.test", "Password@123")
	bobTok := loginUser(t, h, "bob@file.test", "Password@123")

	recProj := doJSON(t, h, http.MethodPost, "/api/v1/projects", aliceTok, map[string]any{"name": "Docs"})
	var proj struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recProj.Body.Bytes(), &proj)

	recTask := doJSON(t, h, http.MethodPost, "/api/v1/projects/"+proj.Data.ID+"/tasks", aliceTok, map[string]any{"title": "Deliverable"})
	var tsk struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recTask.Body.Bytes(), &tsk)

	upload := func(tok, fname string, content []byte) *httptest.ResponseRecorder {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		fw, _ := w.CreateFormFile("file", fname)
		_, _ = fw.Write(content)
		_ = w.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+tsk.Data.ID+"/attachments", &body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Valid text file upload
	recUp := upload(aliceTok, "notes.txt", []byte("ProjectSphere deliverable content"))
	if recUp.Code != http.StatusCreated {
		t.Fatalf("expected 201 on valid upload, got %d: %s", recUp.Code, recUp.Body.String())
	}
	var att struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recUp.Body.Bytes(), &att)

	// Invalid executable bytes must be rejected
	recBad := upload(aliceTok, "malware.exe", []byte{0x4D, 0x5A, 0x90, 0x00, 0x03, 0x00})
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on disallowed MIME upload, got %d: %s", recBad.Code, recBad.Body.String())
	}

	// Authorized download succeeds
	reqDl := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.Data.ID+"/download", nil)
	reqDl.Header.Set("Authorization", "Bearer "+aliceTok)
	recDl := httptest.NewRecorder()
	h.ServeHTTP(recDl, reqDl)
	if recDl.Code != http.StatusOK || !strings.Contains(recDl.Body.String(), "deliverable content") {
		t.Fatalf("expected 200 and matching content, got %d", recDl.Code)
	}

	// Cross-tenant download must return 404
	reqCross := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.Data.ID+"/download", nil)
	reqCross.Header.Set("Authorization", "Bearer "+bobTok)
	recCross := httptest.NewRecorder()
	h.ServeHTTP(recCross, reqCross)
	if recCross.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on cross-tenant download, got %d", recCross.Code)
	}

	// Unauthenticated download must return 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/attachments/"+att.Data.ID+"/download", nil)
	recUnauth := httptest.NewRecorder()
	h.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated download, got %d", recUnauth.Code)
	}
}

func TestChangePasswordFlow(t *testing.T) {
	_, h, cfg := setupTestServer(t)
	tok := loginUser(t, h, cfg.SeedSuperAdminEmail, cfg.SeedSuperAdminPass)

	// Weak new password must be rejected
	recWeak := doJSON(t, h, http.MethodPatch, "/api/v1/auth/password", tok, map[string]string{
		"current_password": cfg.SeedSuperAdminPass,
		"new_password":     "weakpass",
	})
	if recWeak.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on weak password, got %d", recWeak.Code)
	}

	// Wrong current password must return 401
	recWrong := doJSON(t, h, http.MethodPatch, "/api/v1/auth/password", tok, map[string]string{
		"current_password": "Wrong@123",
		"new_password":     "NewStrong@123",
	})
	if recWrong.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong current password, got %d", recWrong.Code)
	}

	// Valid password change succeeds and new password works for login
	recOK := doJSON(t, h, http.MethodPatch, "/api/v1/auth/password", tok, map[string]string{
		"current_password": cfg.SeedSuperAdminPass,
		"new_password":     "NewStrong@123",
	})
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on password change, got %d: %s", recOK.Code, recOK.Body.String())
	}
	_ = loginUser(t, h, cfg.SeedSuperAdminEmail, "NewStrong@123")
}
