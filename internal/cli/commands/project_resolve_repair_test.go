package commands

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.kenn.io/kata/internal/cli/clitest"
	"go.kenn.io/kata/internal/config"
)

// A renamed project resolves through its alias even when the workspace cannot
// write .kata.toml (for example a read-only mount). A read command must show
// its result and warn about the new name and the binding it could not update.
func TestReadCommandWarnsWhenRenamedProjectBindingCannotBeUpdated(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("read-only .kata.toml needs non-root POSIX permissions")
	}
	dir := t.TempDir()
	binding := filepath.Join(dir, config.ProjectConfigFilename)
	original := "version = 1\n[project]\nname = \"old-project\"\n"
	require.NoError(t, os.WriteFile(binding, []byte(original), 0o600))
	require.NoError(t, os.Chmod(binding, 0o400)) //nolint:gosec // G302: read-only binding makes the repair fail
	t.Cleanup(func() { _ = os.Chmod(binding, 0o600) })

	var resolveBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/projects/resolve":
			require.NoError(t, json.NewDecoder(r.Body).Decode(&resolveBody))
			_, _ = w.Write([]byte(`{"project":{"id":7,"name":"new-project"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/projects/7/issues":
			_, _ = w.Write([]byte(`{"issues":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/issues":
			_, _ = w.Write([]byte(`{"issues":[],"total":0}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	stdout, stderr, err := clitest.ExecuteRootCapture(t,
		clitest.ContextWithBaseURL(t.Context(), server.URL),
		"--workspace", dir, "list", "--status", "all", "--json")
	require.NoError(t, err, stderr)
	assert.Equal(t, "old-project", resolveBody["name"], "the stale binding reaches the daemon for alias-first repair")
	assert.Contains(t, stdout, `"issues"`, "the read command still prints its result")
	assert.Contains(t, stderr, `project "old-project" is now "new-project"`)
	assert.Contains(t, stderr, "could not update .kata.toml")

	after, readErr := os.ReadFile(binding) //nolint:gosec // test-controlled path
	require.NoError(t, readErr)
	assert.Equal(t, original, string(after), "the binding is unchanged when the rewrite fails")
}
