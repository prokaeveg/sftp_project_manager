package config

import (
	"awesomeProject/internal/transport"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceStoreSeparatesAndReopens(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	store, err := NewWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := Project{ID: "p", Name: "Проект", LocalRoot: root, Connections: []ProjectConnection{{ID: "c", Name: "Сервер", RootPath: "/", Connection: transport.Connection{Mode: "manual", Host: "example.test", User: "personal-user", IdentityFile: "private-key-path"}}}}
	settings := Settings{SchemaVersion: SchemaVersion, Projects: []Project{p}, ActiveProjectID: "p", ActiveConnectionID: "c"}
	if err := store.Save(settings); err != nil {
		t.Fatal(err)
	}
	portable, err := os.ReadFile(filepath.Join(root, ProjectDirectory, "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{root, "personal-user", "private-key-path"} {
		if strings.Contains(string(portable), secret) {
			t.Fatalf("personal field leaked: %s", portable)
		}
	}
	index, err := os.ReadFile(filepath.Join(dir, "application.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(index), "example.test") {
		t.Fatal("connection stored in index")
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Projects[0].Connections[0].Connection.User != "personal-user" {
		t.Fatal("personal settings lost")
	}
	// A different installation opens project settings directly from its root.
	opened, err := LoadProject(root)
	if err != nil || opened.Name != p.Name {
		t.Fatalf("open: %+v, %v", opened, err)
	}
	if err := os.WriteFile(filepath.Join(root, ProjectDirectory, "project.json"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(); err == nil {
		t.Fatal("corruption ignored")
	}
}

func TestWorkspaceStoreDoesNotMigrateLegacySettings(t *testing.T) {
	dir := t.TempDir()
	original := []byte(`{"schemaVersion":1,"projectName":"old"}`)
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, original, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := NewWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil || loaded.ProjectName != "" || len(loaded.Projects) != 0 {
		t.Fatalf("legacy loaded: %+v %v", loaded, err)
	}
	if err := store.Save(loaded); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(file)
	if string(got) != string(original) {
		t.Fatal("legacy modified")
	}
}

func TestWorkspaceStoreRejectsBlockedDirectoryAndPreservesCorruptPersonalFile(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(map[bool]string{false: "blocked", true: "corrupt-personal"}[corrupt], func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ProjectDirectory)
			if corrupt {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "workspace.json"), []byte("broken"), 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(dir, []byte("occupied"), 0600); err != nil {
				t.Fatal(err)
			}
			store, err := NewWorkspace(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			err = store.Save(Settings{SchemaVersion: SchemaVersion, Projects: []Project{{ID: "p", Name: "P", LocalRoot: root}}, ActiveProjectID: "p"})
			if err == nil {
				t.Fatal("invalid target accepted")
			}
			if corrupt {
				if _, err := os.Stat(filepath.Join(dir, "project.json")); !os.IsNotExist(err) {
					t.Fatal("partial project written before validation")
				}
			}
		})
	}
}

func TestWorkspaceSelectionDoesNotOverwriteExternalEditsOrMissingRoots(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	store, err := NewWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	settings := Settings{SchemaVersion: SchemaVersion, Projects: []Project{{ID: "p", Name: "P", LocalRoot: root}}, ActiveProjectID: "p"}
	if err := store.Save(settings); err != nil {
		t.Fatal(err)
	}
	settings, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, ProjectDirectory, "project.json")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	external := strings.Replace(string(data), `"name": "P"`, `"name": "External edit"`, 1)
	if err := os.WriteFile(file, []byte(external), 0600); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(settings); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(file)
	if string(got) != external {
		t.Fatal("selection overwrote external edit")
	}
	// Simulate a removed project directory without deleting any user files.
	if err := os.Rename(filepath.Join(root, ProjectDirectory), filepath.Join(root, "moved-settings")); err != nil {
		t.Fatal(err)
	}
	restarted, err := NewWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := restarted.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Projects) != 1 {
		t.Fatal("recent project lost")
	}
	if err := restarted.Save(loaded); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ProjectDirectory)); !os.IsNotExist(err) {
		t.Fatal("missing settings recreated from index")
	}
}

func TestWorkspacePersonalFileIsIgnoredInExistingIgnoreFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ProjectDirectory)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("# user rules\n!workspace.json\n"), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := NewWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(Settings{SchemaVersion: SchemaVersion, Projects: []Project{{ID: "p", Name: "P", LocalRoot: root}}, ActiveProjectID: "p"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "# user rules") || !strings.HasSuffix(string(data), "/workspace.json\n/.settings-*\n") {
		t.Fatalf("ignore rules: %s", data)
	}
}
