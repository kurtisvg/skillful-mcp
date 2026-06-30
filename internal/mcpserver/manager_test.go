package mcpserver

import (
	"testing"

	"github.com/kurtisvg/skillful-mcp/internal/config"
)

func TestNewManagerAllowFailure(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	t.Run("global allowFailure skips failed server", func(t *testing.T) {
		t.Parallel()

		cfgs := map[string]config.Server{
			"good": &config.StdioServer{Command: "good"},
			"bad":  &config.StdioServer{Command: "nonexistent-cmd-that-will-fail"},
		}

		m, err := NewManager(ctx, cfgs, boolPtr(true))
		if err != nil {
			t.Fatalf("expected no error with global allowFailure=true, got: %v", err)
		}
		defer m.Close()

		if len(m.servers) != 0 {
			t.Errorf("expected 0 servers (both failed to connect), got %d", len(m.servers))
		}
	})

	t.Run("server allowFailure true overrides global false", func(t *testing.T) {
		t.Parallel()

		cfgs := map[string]config.Server{
			"bad": &config.StdioServer{
				Command: "nonexistent-cmd",
				ServerOptions: config.ServerOptions{
					AllowFailure: boolPtr(true),
				},
			},
		}

		m, err := NewManager(ctx, cfgs, boolPtr(false))
		if err != nil {
			t.Fatalf("expected no error with server allowFailure=true, got: %v", err)
		}
		defer m.Close()

		if len(m.servers) != 0 {
			t.Errorf("expected 0 servers, got %d", len(m.servers))
		}
	})

	t.Run("server allowFailure false overrides global true", func(t *testing.T) {
		t.Parallel()

		cfgs := map[string]config.Server{
			"bad": &config.StdioServer{
				Command: "nonexistent-cmd",
				ServerOptions: config.ServerOptions{
					AllowFailure: boolPtr(false),
				},
			},
		}

		m, err := NewManager(ctx, cfgs, boolPtr(true))
		if err == nil {
			if m != nil {
				m.Close()
			}
			t.Fatal("expected error when server allowFailure=false overrides global true")
		}
	})

	t.Run("no allowFailure and global false returns error", func(t *testing.T) {
		t.Parallel()

		cfgs := map[string]config.Server{
			"bad": &config.StdioServer{Command: "nonexistent-cmd"},
		}

		_, err := NewManager(ctx, cfgs, boolPtr(false))
		if err == nil {
			t.Fatal("expected error when server fails and allowFailure is false")
		}
	})

	t.Run("mixed servers with allowFailure", func(t *testing.T) {
		t.Parallel()

		sGood, err := NewServerFromSession(ctx, startFakeServer(t, ctx, []string{"tool_good"}, nil))
		if err != nil {
			t.Fatal(err)
		}

		cfgs := map[string]config.Server{
			"good": &config.StdioServer{Command: "good"},
			"bad":  &config.StdioServer{Command: "nonexistent-cmd"},
		}

		m, _ := NewManager(ctx, cfgs, boolPtr(true))
		if m != nil {
			m.Close()
		}
		_ = sGood.Close()
	})
}

func boolPtr(b bool) *bool {
	return &b
}

func TestGetServer(t *testing.T) {
	t.Parallel()

	m, err := NewManagerFromServers(map[string]*Server{
		"alpha": {},
		"bravo": {},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("existing server", func(t *testing.T) {
		t.Parallel()
		s, err := m.GetServer("alpha")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s == nil {
			t.Fatal("expected non-nil server")
		}
	})

	t.Run("unknown server", func(t *testing.T) {
		t.Parallel()
		_, err := m.GetServer("nonexistent")
		if err == nil {
			t.Fatal("expected error for unknown server")
		}
	})
}

func TestListServerNames(t *testing.T) {
	t.Parallel()

	t.Run("returns all names", func(t *testing.T) {
		t.Parallel()
		m, err := NewManagerFromServers(map[string]*Server{
			"charlie": {},
			"alpha":   {},
			"bravo":   {},
		})
		if err != nil {
			t.Fatal(err)
		}

		names := m.ListServerNames()
		if len(names) != 3 {
			t.Fatalf("got %d names, want 3", len(names))
		}
		nameSet := map[string]bool{}
		for _, n := range names {
			nameSet[n] = true
		}
		for _, expected := range []string{"alpha", "bravo", "charlie"} {
			if !nameSet[expected] {
				t.Errorf("missing expected name %q", expected)
			}
		}
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		m, err := NewManagerFromServers(map[string]*Server{})
		if err != nil {
			t.Fatal(err)
		}
		names := m.ListServerNames()
		if len(names) != 0 {
			t.Errorf("expected empty, got %v", names)
		}
	})
}

func TestAllTools(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	s1, err := NewServerFromSession(ctx, startFakeServer(t, ctx, []string{"tool_a"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	s2, err := NewServerFromSession(ctx, startFakeServer(t, ctx, []string{"tool_b"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManagerFromServers(map[string]*Server{"alpha": s1, "beta": s2})
	if err != nil {
		t.Fatal(err)
	}

	tools := m.AllTools()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
}

func TestManagerServerTools(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	s1, err := NewServerFromSession(ctx, startFakeServer(t, ctx, []string{"tool_a"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	s2, err := NewServerFromSession(ctx, startFakeServer(t, ctx, []string{"tool_b"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManagerFromServers(map[string]*Server{"alpha": s1, "beta": s2})
	if err != nil {
		t.Fatal(err)
	}

	tools := m.ServerTools("alpha")
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool for alpha, got %d", len(tools))
	}
	if tools[0].ResolvedName != "tool_a" {
		t.Errorf("expected tool_a, got %q", tools[0].ResolvedName)
	}

	tools = m.ServerTools("nonexistent")
	if len(tools) != 0 {
		t.Errorf("expected 0 tools for nonexistent, got %d", len(tools))
	}
}

func TestManagerClose(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	session := startFakeServer(t, ctx, []string{"tool"}, nil)
	srv, err := NewServerFromSession(ctx, session)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManagerFromServers(map[string]*Server{"s": srv})
	if err != nil {
		t.Fatal(err)
	}

	// Should not panic on multiple closes.
	m.Close()
	m.Close()
}
