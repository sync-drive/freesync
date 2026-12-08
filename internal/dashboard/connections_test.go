package dashboard

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/devchux/freesync/internal/config"
	"github.com/devchux/freesync/internal/service"
)

func TestDashboardConnectionsPreserveLegacyAndRejectDuplicateNames(t *testing.T) {
	dir := t.TempDir()
	connections, err := readDashboardConnections(dir)
	if err != nil || len(connections) != 0 {
		t.Fatalf("read empty dashboard: %v, %v", connections, err)
	}
	makeConfig := func(bucket string) config.StorageSettings {
		return config.StorageSettings{StorageConfig: service.StorageConfig{
			Provider: service.StorageS3,
			S3:       service.S3StorageConfig{Bucket: bucket},
		}}
	}
	if err := config.WriteSettings(filepath.Join(dir, "storage.json"), makeConfig("original")); err != nil {
		t.Fatal(err)
	}
	for name, bucket := range map[string]string{"Work": "work-bucket", "Personal": "personal-bucket"} {
		if err := saveDashboardConnection(dir, savedDashboardConnection{name, makeConfig(bucket)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveDashboardConnection(dir, savedDashboardConnection{"WORK", makeConfig("replacement")}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("duplicate save: expected os.ErrExist, got %v", err)
	}
	connections, err = readDashboardConnections(dir)
	if err != nil || len(connections) != 3 {
		t.Fatalf("read saved connections: %v, %v", connections, err)
	}
	for id, bucket := range map[string]string{
		"default": "original", connectionID("Work"): "work-bucket", connectionID("Personal"): "personal-bucket",
	} {
		saved, err := readDashboardConnection(dir, id)
		if err != nil || saved.Settings.S3.Bucket != bucket {
			t.Fatalf("read %q: expected bucket %q, got %q (%v)", id, bucket, saved.Settings.S3.Bucket, err)
		}
	}
}

func TestDisconnectSavedConnection(t *testing.T) {
	dir := t.TempDir()
	cfg := config.StorageSettings{StorageConfig: service.StorageConfig{Provider: service.StorageS3}}
	if err := config.WriteSettings(filepath.Join(dir, "storage.json"), cfg); err != nil {
		t.Fatal(err)
	}
	id := connectionID("Work")
	if err := saveDashboardConnection(dir, savedDashboardConnection{"Work", cfg}); err != nil {
		t.Fatal(err)
	}
	dashboard := dashboardStorage{dir: dir}
	remove := func(origin string) int {
		req := httptest.NewRequest(http.MethodDelete, "http://localhost/api/direct/connections/"+id, nil)
		req.Header.Set("Origin", origin)
		req.SetPathValue("connection", id)
		response := httptest.NewRecorder()
		dashboard.disconnect(response, req)
		return response.Code
	}
	if status := remove("https://example.com"); status != http.StatusForbidden {
		t.Fatalf("foreign origin returned %d", status)
	}
	dashboard.done = make(chan struct{})
	dashboard.status.ConnectionID = id
	if status := remove("http://localhost"); status != http.StatusConflict {
		t.Fatalf("mounted connection returned %d", status)
	}
	dashboard.done = nil
	for range 2 {
		if status := remove("http://localhost"); status != http.StatusNoContent {
			t.Fatalf("disconnect returned %d", status)
		}
	}
	connections, err := readDashboardConnections(dir)
	if err != nil || len(connections) != 1 || connections[0].ID != "default" {
		t.Fatalf("unexpected remaining connections: %v, %v", connections, err)
	}
}
