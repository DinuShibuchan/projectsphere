package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type wsMsg struct {
	Type     string          `json:"type"`
	TenantID string          `json:"tenant_id"`
	Payload  json.RawMessage `json:"payload"`
}

func dialWS(t *testing.T, baseURL, token string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(baseURL, "http") + "/api/v1/ws"
	if token != "" {
		wsURL += "?token=" + token
	}
	return websocket.DefaultDialer.Dial(wsURL, nil)
}

func readWSMessage(t *testing.T, conn *websocket.Conn, timeout time.Duration) (wsMsg, error) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		return wsMsg{}, err
	}
	var msg wsMsg
	err = json.Unmarshal(raw, &msg)
	return msg, err
}

func TestWebSocketAuthIsolationAndRealtimeDelivery(t *testing.T) {
	_, h, cfg := setupTestServer(t)
	srv := httptest.NewServer(h)
	defer srv.Close()

	// 1. Unauthenticated connection must fail with 401
	_, resp, err := dialWS(t, srv.URL, "")
	if err == nil || (resp != nil && resp.StatusCode != http.StatusUnauthorized) {
		t.Fatalf("expected 401 for unauthenticated WS, got err=%v resp=%v", err, resp)
	}

	// 2. Super Admin must be blocked (403)
	superTok := loginUser(t, h, cfg.SeedSuperAdminEmail, cfg.SeedSuperAdminPass)
	_, respSA, errSA := dialWS(t, srv.URL, superTok)
	if errSA == nil || (respSA != nil && respSA.StatusCode != http.StatusForbidden) {
		t.Fatalf("expected 403 for SUPER_ADMIN WS, got err=%v resp=%v", errSA, respSA)
	}

	// Setup Tenant A (Alice + Tim + Non-Member Ned) and Tenant B (Bob)
	_ = doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name": "Alpha WS", "slug": "alphaws", "contact_email": "c@aws.test",
		"admin_name": "Alice", "admin_email": "alice@ws.test", "admin_password": "Password@123",
	})
	_ = doJSON(t, h, http.MethodPost, "/api/v1/admin/tenants", superTok, map[string]string{
		"name": "Beta WS", "slug": "betaws", "contact_email": "c@bws.test",
		"admin_name": "Bob", "admin_email": "bob@ws.test", "admin_password": "Password@123",
	})

	aliceTok := loginUser(t, h, "alice@ws.test", "Password@123")
	bobTok := loginUser(t, h, "bob@ws.test", "Password@123")

	recTim := doJSON(t, h, http.MethodPost, "/api/v1/users", aliceTok, map[string]string{
		"full_name": "Tim", "email": "tim@ws.test", "password": "Password@123", "role": "TEAM_MEMBER",
	})
	var timUser struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recTim.Body.Bytes(), &timUser)

	_ = doJSON(t, h, http.MethodPost, "/api/v1/users", aliceTok, map[string]string{
		"full_name": "Ned", "email": "ned@ws.test", "password": "Password@123", "role": "TEAM_MEMBER",
	})
	timTok := loginUser(t, h, "tim@ws.test", "Password@123")
	nedTok := loginUser(t, h, "ned@ws.test", "Password@123")

	// Connect Alice, Tim, Ned (Tenant A), and Bob (Tenant B)
	connAlice, _, err := dialWS(t, srv.URL, aliceTok)
	if err != nil {
		t.Fatalf("alice dial failed: %v", err)
	}
	defer connAlice.Close()

	connTim, _, err := dialWS(t, srv.URL, timTok)
	if err != nil {
		t.Fatalf("tim dial failed: %v", err)
	}

	connNed, _, err := dialWS(t, srv.URL, nedTok)
	if err != nil {
		t.Fatalf("ned dial failed: %v", err)
	}
	defer connNed.Close()

	connBob, _, err := dialWS(t, srv.URL, bobTok)
	if err != nil {
		t.Fatalf("bob dial failed: %v", err)
	}
	defer connBob.Close()

	// Test PING -> PONG
	if err := connAlice.WriteJSON(map[string]string{"type": "PING"}); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	pong, err := readWSMessage(t, connAlice, 2*time.Second)
	if err != nil || pong.Type != "PONG" {
		t.Fatalf("expected PONG, got %+v err=%v", pong, err)
	}

	// Alice creates a project (Tim is NOT a project member yet, Ned is NOT a member) and assigns a task to Tim
	recProj := doJSON(t, h, http.MethodPost, "/api/v1/projects", aliceTok, map[string]any{"name": "WS Project"})
	var proj struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(recProj.Body.Bytes(), &proj)

	recTask := doJSON(t, h, http.MethodPost, "/api/v1/projects/"+proj.Data.ID+"/tasks", aliceTok, map[string]any{
		"title":       "Real-Time Task",
		"assignee_id": timUser.Data.ID,
	})
	if recTask.Code != http.StatusCreated {
		t.Fatalf("create task failed: %d", recTask.Code)
	}

	// Alice (ORG_ADMIN) must receive TASK_CREATED
	msgAlice, err := readWSMessage(t, connAlice, 2*time.Second)
	if err != nil || msgAlice.Type != "TASK_CREATED" {
		t.Fatalf("expected Alice TASK_CREATED, got %+v err=%v", msgAlice, err)
	}

	// Tim (assignee) must receive TASK_CREATED and NOTIFICATION_CREATED
	m1, err1 := readWSMessage(t, connTim, 2*time.Second)
	m2, err2 := readWSMessage(t, connTim, 2*time.Second)
	if err1 != nil || err2 != nil {
		t.Fatalf("expected 2 WS messages for Tim, got err1=%v err2=%v", err1, err2)
	}
	types := map[string]bool{m1.Type: true, m2.Type: true}
	if !types["TASK_CREATED"] || !types["NOTIFICATION_CREATED"] {
		t.Fatalf("expected TASK_CREATED and NOTIFICATION_CREATED for Tim, got %v", types)
	}

	// Ned (unrelated TEAM_MEMBER) and Bob (Tenant B) must NOT receive anything
	if _, err := readWSMessage(t, connNed, 250*time.Millisecond); err == nil {
		t.Fatal("expected unrelated TEAM_MEMBER Ned not to receive task event")
	}
	if _, err := readWSMessage(t, connBob, 250*time.Millisecond); err == nil {
		t.Fatal("expected cross-tenant Bob not to receive Tenant A task event")
	}

	// Disconnect and reconnect Tim cleanly
	_ = connTim.Close()
	connTim2, _, err := dialWS(t, srv.URL, timTok)
	if err != nil {
		t.Fatalf("tim reconnect failed: %v", err)
	}
	_ = connTim2.Close()
}
