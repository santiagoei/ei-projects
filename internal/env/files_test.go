package env

import (
	"os"
	"path/filepath"
	"testing"
)

func TestServiceFilesSplitAcrossCOMPOSE_FILE(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".env", "# comment\nFOO=1\nCOMPOSE_FILE=docker-compose.yml:docker-compose.extra.yml\n")
	write("docker-compose.yml", "services:\n  database:\n    image: db\n  web:\n    image: web\n")
	// depends on a service of the other file: must still be read
	write("docker-compose.extra.yml", "services:\n  worker:\n    image: w\n    links:\n      - database\n")

	main := filepath.Join(dir, "docker-compose.yml")
	got := ServiceFiles(main)
	want := map[string]string{
		"database": "docker-compose.yml",
		"web":      "docker-compose.yml",
		"worker":   "docker-compose.extra.yml",
	}
	if len(got) != len(want) {
		t.Fatalf("ServiceFiles = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("service %s: file %q, want %q", k, got[k], v)
		}
	}
}

func TestServiceFilesWithoutCOMPOSE_FILEUsesDetectedFile(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "docker-compose.yml")
	if err := os.WriteFile(main, []byte("services:\n  web:\n    image: w\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ServiceFiles(main)
	if got["web"] != "docker-compose.yml" || len(got) != 1 {
		t.Fatalf("ServiceFiles = %v", got)
	}
}
