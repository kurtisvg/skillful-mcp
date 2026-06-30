package mcpserver

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/kurtisvg/skillful-mcp/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Manager struct {
	servers map[string]*Server
	tools   []Tool
}

// NewManager creates a Manager by connecting to all servers in the config.
// When allowFailure is set, servers whose connection fails are skipped
// with a warning instead of returning an error. Server-level allowFailure
// takes precedence over the global setting.
func NewManager(ctx context.Context, cfgs map[string]config.Server, allowFailure *bool) (*Manager, error) {
	m := &Manager{servers: make(map[string]*Server)}

	for name, srv := range cfgs {
		s, err := NewServer(ctx, srv)
		if err != nil {
			if shouldSkip(srv.Options().AllowFailure, allowFailure) {
				slog.Warn("skipping failed server", "server", name, "error", err)
				continue
			}
			m.Close()
			return nil, fmt.Errorf("connecting to %q: %w", name, err)
		}
		m.servers[name] = s
		slog.Info("connected to server", "server", name)
	}

	tools, err := resolveTools(m.servers)
	if err != nil {
		m.Close()
		return nil, err
	}
	m.tools = tools
	return m, nil
}

// shouldSkip checks whether a connection failure should be skipped.
// Server-level allowFailure takes precedence over the global setting.
// When both are nil, the failure is not skipped (preserving the original behavior).
func shouldSkip(serverAllow, globalAllow *bool) bool {
	if serverAllow != nil {
		return *serverAllow
	}
	if globalAllow != nil {
		return *globalAllow
	}
	return false
}

// NewManagerFromServers creates a Manager from pre-built Servers (useful for testing).
func NewManagerFromServers(servers map[string]*Server) (*Manager, error) {
	m := &Manager{servers: servers}
	tools, err := resolveTools(m.servers)
	if err != nil {
		return nil, err
	}
	m.tools = tools
	return m, nil
}

// resolveTools resolves tool names across all servers, prefixing with
// server name only when multiple servers define a tool with the same name.
func resolveTools(servers map[string]*Server) ([]Tool, error) {
	type entry struct {
		serverName string
		tool       *mcp.Tool
	}

	byName := make(map[string][]entry)
	for name, srv := range servers {
		for _, tool := range srv.tools {
			byName[tool.Name] = append(byName[tool.Name], entry{name, tool})
		}
	}

	var resolved []Tool
	for name, entries := range byName {
		if len(entries) == 1 {
			t, err := newTool(name, name, entries[0].serverName, entries[0].tool)
			if err != nil {
				return nil, err
			}
			resolved = append(resolved, t)
		} else {
			for _, e := range entries {
				t, err := newTool(e.serverName+"_"+name, name, e.serverName, e.tool)
				if err != nil {
					return nil, err
				}
				resolved = append(resolved, t)
			}
		}
	}
	return resolved, nil
}

func (m *Manager) GetServer(name string) (*Server, error) {
	s, ok := m.servers[name]
	if !ok {
		return nil, fmt.Errorf("unknown server: %q", name)
	}
	return s, nil
}

func (m *Manager) ListServerNames() []string {
	names := make([]string, 0, len(m.servers))
	for name := range m.servers {
		names = append(names, name)
	}
	return names
}

func (m *Manager) AllTools() []Tool {
	return m.tools
}

func (m *Manager) ServerTools(name string) []Tool {
	var tools []Tool
	for _, t := range m.tools {
		if t.ServerName == name {
			tools = append(tools, t)
		}
	}
	return tools
}

func (m *Manager) Close() {
	for name, s := range m.servers {
		if err := s.Close(); err != nil {
			slog.Warn("error closing server", "server", name, "error", err)
		}
	}
}
