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

func TestBackupConfigStorageRoundTrip(t *testing.T) {
	for _, operation := range []string{"create", "update", "read"} {
		t.Run(operation, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/backup-configs/database-id" {
					t.Errorf("unexpected request path: %s", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				method := http.MethodPut
				if operation == "read" {
					method = http.MethodGet
				}
				if r.Method != method {
					t.Errorf("request method = %q, want %q", r.Method, method)
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}
				if r.Method == http.MethodPut {
					var body struct {
						StorageId *string `json:"storageId"`
						Storages  []struct {
							StorageId string `json:"storageId"`
						} `json:"storages"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode request body: %v", err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					if body.StorageId != nil || len(body.Storages) != 1 || body.Storages[0].StorageId != "storage-id" {
						t.Error("backup config must send a single destination in storages, not a top-level storageId")
						w.WriteHeader(http.StatusBadRequest)
						return
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"databaseId":"database-id","isBackupsEnabled":true,"encryption":"ENCRYPTED","storages":[{"storageId":"storage-id","sync":{"storedBackupCount":0,"pendingBackupCount":0,"failingBackupCount":0}}],"settings":{"type":"LOGICAL","schedule":{"type":"DAILY"},"retention":{"policy":"COUNT","count":30}}}`))
			}))
			defer server.Close()

			client := NewDatabasusClient(server.URL+"/api/v1", "session-secret", true)
			model := BackupConfigResourceModel{
				DatabaseId: types.StringValue("database-id"),
				StorageId:  types.StringValue("storage-id"),
			}
			var response *BackupConfigResponseModel
			var err error
			switch operation {
			case "create":
				response, err = client.CreateBackupConfig(context.Background(), model)
			case "update":
				response, err = client.UpdateBackupConfig(context.Background(), model)
			case "read":
				var details *ErrorDetails
				response, details = client.GetBackupConfig(context.Background(), "database-id")
				if details != nil {
					err = details
				}
			}
			if err != nil {
				t.Fatalf("%s backup config: %v", operation, err)
			}
			data := BackupConfigResourceModel{StorageId: types.StringValue("stale-storage-id")}
			MapResponseToBackupConfigResourceModel(response, &data)
			if got := data.StorageId.ValueString(); got != "storage-id" {
				t.Fatalf("storage_id = %q, want storage-id", got)
			}
			if got := data.DatabaseId.ValueString(); got != "database-id" {
				t.Fatalf("database_id = %q, want database-id", got)
			}
		})
	}
}

func TestMapBackupConfigStorageResponse(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want string
	}{
		{name: "current", body: `{"storages":[{"storageId":"storage-id"}]}`, want: "storage-id"},
		{name: "empty", body: `{"storages":[]}`, want: ""},
		{name: "missing", body: `{}`, want: ""},
		{name: "legacy", body: `{"storageId":"legacy-storage-id"}`, want: "legacy-storage-id"},
		{name: "legacy null", body: `{"storageId":null}`, want: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var response BackupConfigResponseModel
			if err := json.Unmarshal([]byte(test.body), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			data := BackupConfigResourceModel{StorageId: types.StringValue("stale-storage-id")}
			MapResponseToBackupConfigResourceModel(&response, &data)
			if got := data.StorageId.ValueString(); got != test.want {
				t.Fatalf("storage_id = %q, want %q", got, test.want)
			}
		})
	}
}
