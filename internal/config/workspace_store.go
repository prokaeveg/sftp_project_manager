package config

import (
	"awesomeProject/internal/exclusion"
	"awesomeProject/internal/mapping"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const ProjectDirectory = exclusion.ProjectDirectory

// NewWorkspace stores only the recent-project index and app preferences beside
// the executable. Legacy settings.json is deliberately never read or modified.
func NewWorkspace(dir string) (*Store, error) {
	s, err := New(dir)
	if err == nil {
		s.workspace = true
		s.projectSnapshots = map[string][]byte{}
	}
	return s, err
}

type personalConnection struct {
	User           string `json:"user,omitempty"`
	IdentityFile   string `json:"identityFile,omitempty"`
	ConfigPath     string `json:"configPath,omitempty"`
	KnownHostsFile string `json:"knownHostsFile,omitempty"`
}
type workspaceFile struct {
	Color       string                        `json:"color,omitempty"`
	GlowSize    int                           `json:"glowSize,omitempty"`
	Connections map[string]personalConnection `json:"connections"`
}

func projectFile(root, name string) (string, error) {
	m, err := mapping.New(root, "/")
	if err != nil {
		return "", err
	}
	remote, err := m.LocalToRemote(ProjectDirectory + "/" + name)
	if err != nil {
		return "", err
	}
	return m.RemoteToLocal(remote)
}

// LoadProject opens an existing project without changing its files. Absolute
// local roots are supplied by the caller, so a checkout can move between PCs.
func LoadProject(root string) (Project, error) {
	file, err := projectFile(root, "project.json")
	if err != nil {
		return Project{}, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return Project{}, err
	}
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return Project{}, fmt.Errorf("настройки проекта %s: %w", file, err)
	}
	p.LocalRoot = root
	personalPath, err := projectFile(root, "workspace.json")
	if err != nil {
		return Project{}, err
	}
	var personal workspaceFile
	data, err = os.ReadFile(personalPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Project{}, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &personal); err != nil {
			return Project{}, fmt.Errorf("персональные настройки %s: %w", personalPath, err)
		}
	}
	p.Color, p.GlowSize = personal.Color, personal.GlowSize
	for i := range p.Connections {
		c := &p.Connections[i].Connection
		local := personal.Connections[p.Connections[i].ID]
		c.User, c.IdentityFile, c.ConfigPath, c.KnownHostsFile = local.User, local.IdentityFile, local.ConfigPath, local.KnownHostsFile
	}
	p, err = NormalizeProject(p)
	if err != nil {
		return Project{}, err
	}
	check := Settings{SchemaVersion: SchemaVersion, Projects: []Project{p}, ActiveProjectID: p.ID}
	if len(p.Connections) > 0 {
		check.ActiveConnectionID = p.Connections[0].ID
		if len(p.Connections[0].Mappings) > 0 {
			check.ActiveMappingID = p.Connections[0].Mappings[0].ID
		}
	}
	normalizeDefaults(&check)
	if err := validateSettings(check); err != nil {
		return Project{}, fmt.Errorf("настройки проекта %s: %w", file, err)
	}
	return check.Projects[0], nil
}

func saveProjectFile(p Project) error {
	file, err := projectFile(p.LocalRoot, "project.json")
	if err != nil {
		return err
	}
	if data, err := os.ReadFile(file); err == nil {
		var existing Project
		if err := json.Unmarshal(data, &existing); err != nil {
			return fmt.Errorf("повреждены настройки проекта: %w", err)
		}
		if existing.ID != p.ID {
			return errors.New("в этом корне уже сохранён другой проект")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("нет доступа к настройкам проекта: %w", err)
	}
	local := workspaceFile{Color: p.Color, GlowSize: p.GlowSize, Connections: map[string]personalConnection{}}
	p.Connections = append([]ProjectConnection(nil), p.Connections...)
	for i := range p.Connections {
		c := &p.Connections[i].Connection
		local.Connections[p.Connections[i].ID] = personalConnection{c.User, c.IdentityFile, c.ConfigPath, c.KnownHostsFile}
		c.User, c.IdentityFile, c.ConfigPath, c.KnownHostsFile = "", "", "", ""
	}
	p.LocalRoot, p.Color, p.GlowSize = "", "", 0
	type pendingFile struct {
		name    string
		data    []byte
		old     []byte
		existed bool
	}
	var pending []pendingFile
	for _, entry := range []struct {
		name  string
		value any
	}{{"project.json", p}, {"workspace.json", local}} {
		target, err := projectFile(filepath.Dir(dir), entry.name)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(entry.value, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		old, err := os.ReadFile(target)
		if err == nil {
			if !json.Valid(old) {
				return fmt.Errorf("повреждены настройки: %s", target)
			}
			if bytes.Equal(old, data) {
				continue
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		pending = append(pending, pendingFile{entry.name, data, old, err == nil})
	}
	// Never edit the user's repository-wide ignore file.
	ignore, err := projectFile(filepath.Dir(dir), ".gitignore")
	if err != nil {
		return err
	}
	ignoreData, err := os.ReadFile(ignore)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Append required rules after any existing negations, preserving user rules.
	rules := []byte("*")
	if !bytes.HasSuffix(ignoreData, rules) {
		if len(ignoreData) > 0 && ignoreData[len(ignoreData)-1] != '\n' {
			ignoreData = append(ignoreData, '\n')
		}
		ignoreData = append(ignoreData, rules...)
		if err := (&Store{dir: dir}).replace(".gitignore", ignoreData); err != nil {
			return err
		}
	}
	writer := &Store{dir: dir}
	for i, file := range pending {
		if err := writer.replace(file.name, file.data); err != nil {
			// Restore files already replaced if a later write fails.
			for _, previous := range pending[:i] {
				if previous.existed {
					err = errors.Join(err, writer.replace(previous.name, previous.old))
				} else {
					err = errors.Join(err, os.Remove(filepath.Join(dir, previous.name)))
				}
			}
			return fmt.Errorf("сохранение настроек проекта: %w", err)
		}
	}
	return nil
}

func (s *Store) loadWorkspace() (Settings, error) {
	data, err := os.ReadFile(s.path())
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var index Settings
	if err := json.Unmarshal(data, &index); err != nil {
		return Settings{}, fmt.Errorf("повреждён application.json: %w", err)
	}
	for i, ref := range index.Projects {
		p, err := LoadProject(ref.LocalRoot)
		if errors.Is(err, os.ErrNotExist) {
			// Retain the recent-project entry so the UI can show/edit its root.
			p, err = ref, nil
		}
		if err != nil {
			return Settings{}, err
		}
		if p.ID != ref.ID {
			return Settings{}, fmt.Errorf("идентификатор проекта изменён: %s", ref.LocalRoot)
		}
		index.Projects[i] = p
	}
	// External project edits may remove the previously selected server/mapping.
	for _, p := range index.Projects {
		if p.ID == index.ActiveProjectID {
			found := false
			for _, c := range p.Connections {
				if c.ID == index.ActiveConnectionID {
					found = true
					mappingFound := index.ActiveMappingID == "" && len(c.Mappings) == 0
					for _, m := range c.Mappings {
						if m.ID == index.ActiveMappingID {
							mappingFound = true
						}
					}
					if !mappingFound {
						index.ActiveMappingID = ""
						if len(c.Mappings) > 0 {
							index.ActiveMappingID = c.Mappings[0].ID
						}
					}
				}
			}
			if !found {
				index.ActiveConnectionID, index.ActiveMappingID = "", ""
				if len(p.Connections) > 0 {
					c := p.Connections[0]
					index.ActiveConnectionID = c.ID
					if len(c.Mappings) > 0 {
						index.ActiveMappingID = c.Mappings[0].ID
					}
				}
			}
		}
	}
	data, err = json.Marshal(index)
	if err != nil {
		return Settings{}, err
	}
	loaded, err := decode(data)
	if err == nil {
		for _, p := range loaded.Projects {
			s.projectSnapshots[p.ID], _ = json.Marshal(p)
		}
	}
	return loaded, err
}

func (s *Store) saveWorkspace(settings Settings) error {
	if old, err := os.ReadFile(s.path()); err == nil {
		if !json.Valid(old) {
			return errors.New("повреждён application.json")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Canonicalize and validate before touching any project file.
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	canonical, err := decode(data)
	if err != nil {
		return err
	}
	index := canonical
	index.Projects = make([]Project, len(canonical.Projects))
	for i, p := range canonical.Projects {
		snapshot, _ := json.Marshal(p)
		if !bytes.Equal(snapshot, s.projectSnapshots[p.ID]) {
			if err := saveProjectFile(p); err != nil {
				return err
			}
		}
		index.Projects[i] = Project{ID: p.ID, Name: p.Name, LocalRoot: p.LocalRoot}
	}
	index.Profile = nil
	data, err = json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	// Keep the previous index for manual recovery; legacy files are untouched.
	if old, err := os.ReadFile(s.path()); err == nil {
		if !json.Valid(old) {
			return errors.New("повреждён application.json")
		}
		if err := s.replace("application.json.bak", old); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := s.replace("application.json", append(data, '\n')); err != nil {
		return err
	}
	for _, p := range canonical.Projects {
		s.projectSnapshots[p.ID], _ = json.Marshal(p)
	}
	return nil
}
