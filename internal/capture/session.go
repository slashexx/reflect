package capture

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/slashexx/reflect/pkg/models"
	"gopkg.in/yaml.v3"
)

// Session manages a recording session's lifecycle and persistence.
type Session struct {
	Meta         models.Session
	OutputDir    string
	interactions []models.Interaction
	mu           sync.Mutex
	counter      atomic.Int64
	done         chan struct{}
}

// NewSession creates and initializes a new recording session on disk.
func NewSession(name, target, outputDir string, proxyPort int) (*Session, error) {
	sessionID := fmt.Sprintf("sess_%s", uuid.New().String()[:8])
	if name == "" {
		name = sessionID
	}

	sessionDir := filepath.Join(outputDir, ".reflect", "sessions", name)
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return nil, fmt.Errorf("creating session directory: %w", err)
	}

	s := &Session{
		Meta: models.Session{
			ID:        sessionID,
			Name:      name,
			Target:    target,
			ProxyPort: proxyPort,
			StartedAt: time.Now().UTC(),
		},
		OutputDir: sessionDir,
		done:      make(chan struct{}),
	}

	return s, nil
}

// AddInteraction records a captured HTTP interaction.
func (s *Session) AddInteraction(interaction models.Interaction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := s.counter.Add(1)
	interaction.ID = fmt.Sprintf("int_%04d", idx)
	if interaction.Timestamp.IsZero() {
		interaction.Timestamp = time.Now().UTC()
	}

	s.interactions = append(s.interactions, interaction)
	s.Meta.InteractionCount = int(idx)
}

// Interactions returns a snapshot of all recorded interactions.
func (s *Session) Interactions() []models.Interaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.Interaction, len(s.interactions))
	copy(out, s.interactions)
	return out
}

// Count returns the number of recorded interactions.
func (s *Session) Count() int {
	return int(s.counter.Load())
}

// Stop finalizes the session and writes all data to disk.
func (s *Session) Stop() error {
	s.Meta.EndedAt = time.Now().UTC()
	s.Meta.InteractionCount = s.Count()

	s.mu.Lock()
	s.Meta.Interactions = make([]models.Interaction, len(s.interactions))
	copy(s.Meta.Interactions, s.interactions)
	s.mu.Unlock()

	data, err := yaml.Marshal(s.Meta)
	if err != nil {
		return fmt.Errorf("marshaling session: %w", err)
	}

	sessionFile := filepath.Join(s.OutputDir, "session.yaml")
	if err := atomicWrite(sessionFile, data); err != nil {
		return fmt.Errorf("writing session file: %w", err)
	}

	close(s.done)
	return nil
}

// Done returns a channel that's closed when the session is stopped.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

// atomicWrite writes data to a file via a temp file + rename.
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}

	return os.Rename(tmpName, path)
}

// LoadSession reads a session from disk.
func LoadSession(sessionDir string) (*models.Session, error) {
	data, err := os.ReadFile(filepath.Join(sessionDir, "session.yaml"))
	if err != nil {
		return nil, fmt.Errorf("reading session file: %w", err)
	}

	var sess models.Session
	if err := yaml.Unmarshal(data, &sess); err != nil {
		return nil, fmt.Errorf("parsing session file: %w", err)
	}

	return &sess, nil
}
