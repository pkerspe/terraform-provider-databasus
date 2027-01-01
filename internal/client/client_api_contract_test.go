// Copyright pkerspe 2026, 2027
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestGetJWTUsesDatabasusSessionCookie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("request method = %q, want POST", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/sessions":
			if r.Header.Get("Authorization") != "" || len(r.Cookies()) != 0 {
				t.Error("sign-in request must not include authentication")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "databasus_session", Value: "session-secret", Path: "/api"})
			_, _ = w.Write([]byte(`{"outcome":"COMPLETED","userId":"user-id"}`))
		case "/api/v1/workspaces":
			if r.Header.Get("Authorization") != "" {
				t.Error("workspace request must not include Bearer authentication")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"detail":"send either a session cookie or a Bearer token"}`))
				return
			}
			cookie, err := r.Cookie("databasus_session")
			if err != nil || cookie.Value != "session-secret" {
				t.Error("workspace request must include the sign-in session cookie")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":"workspace-id","name":"test_workspace"}`))
		default:
			t.Errorf("unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	baseURL := server.URL + "/api/v1"
	token, err := GetJWT(baseURL, "admin@example.com", "secret", true)
	if err != nil {
		t.Fatalf("GetJWT returned an error: %v", err)
	}
	if token != "session-secret" {
		t.Fatalf("GetJWT token = %q, want session cookie value", token)
	}

	client := NewDatabasusClient(baseURL, token, true)
	workspace, err := client.CreateWorkspace(context.Background(), "test_workspace")
	if err != nil {
		t.Fatalf("CreateWorkspace returned an error: %v", err)
	}
	if workspace.Id != "workspace-id" || workspace.Name != "test_workspace" {
		t.Fatalf("unexpected workspace: %#v", workspace)
	}
}

func TestMarshallBackupConfigResourceModelUsesCurrentAPIShape(t *testing.T) {
	model := BackupConfigResourceModel{
		Enabled:                          types.BoolValue(true),
		DatabaseId:                       types.StringValue("database-id"),
		StorageId:                        types.StringValue("storage-id"),
		Interval:                         types.StringValue("WEEKLY"),
		TimeOfDay:                        types.StringValue("08:00"),
		Weekday:                          types.Int32Value(3),
		DayOfMonth:                       types.Int32Value(1),
		CronExpression:                   types.StringValue("0 0 * * *"),
		MaxFailedRetryCount:              types.Int32Value(2),
		Encryption:                       types.BoolValue(true),
		RetentionPolicyType:              types.StringValue("COUNT"),
		RetentionCount:                   types.Int32Value(30),
		RetentionTimePeriod:              types.StringValue("MONTH"),
		RetentionGfsHours:                types.Int32Value(24),
		RetentionGfsDays:                 types.Int32Value(14),
		RetentionGfsWeeks:                types.Int32Value(4),
		RetentionGfsMonths:               types.Int32Value(12),
		RetentionGfsYears:                types.Int32Value(3),
		SendNotificationsOnBackupSuccess: types.BoolValue(false),
		SendNotificationsOnBackupFailure: types.BoolValue(true),
	}

	encoded, err := json.Marshal(marshallBackupConfigResourceModel(model))
	if err != nil {
		t.Fatalf("marshal backup config: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatalf("unmarshal backup config: %v", err)
	}
	if body["encryption"] != "ENCRYPTED" {
		t.Fatalf("unexpected common config fields: %#v", body)
	}
	var destinations struct {
		Storages []struct {
			StorageId string `json:"storageId"`
		} `json:"storages"`
	}
	if err := json.Unmarshal(encoded, &destinations); err != nil {
		t.Fatalf("unmarshal backup destinations: %v", err)
	}
	if len(destinations.Storages) != 1 || destinations.Storages[0].StorageId != "storage-id" {
		t.Fatalf("unexpected backup destinations: %#v", destinations.Storages)
	}
	if _, ok := body["storageId"]; ok {
		t.Fatal("storageId belongs inside the storages list, not at the top level")
	}
	settings, ok := body["settings"].(map[string]any)
	if !ok || settings["type"] != "LOGICAL" || settings["maxFailedTriesCount"] != float64(2) {
		t.Fatalf("unexpected settings: %#v", body["settings"])
	}
	if _, ok := body["databaseId"]; ok {
		t.Fatal("databaseId belongs in the URL, not the request body")
	}
}

func TestMapResponseToStorageS3ResourceModelSetsComputedStorageID(t *testing.T) {
	data := StorageS3ResourceModel{}
	MapResponseToStorageS3ResourceModel(&StorageS3ResponseModel{Id: "storage-id"}, &data)
	if got := data.StorageId.ValueString(); got != "storage-id" {
		t.Fatalf("storage_id = %q, want %q", got, "storage-id")
	}
}
