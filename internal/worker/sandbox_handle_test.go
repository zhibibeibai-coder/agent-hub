package worker

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSandboxHandleExecuteUsesControlPlaneWhenAvailable(t *testing.T) {
	var connectCalled bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sandboxes/sb/commands":
			if r.Method != http.MethodPost {
				t.Fatalf("expected POST command request, got %s", r.Method)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"exit_code": 0,
				"stdout":    "control-plane\n",
				"stderr":    "",
			})
		case "/sandboxes/sb/connect":
			connectCalled = true
			http.Error(w, "should not connect envd", http.StatusInternalServerError)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	handle := testSandboxHandle(server.URL)
	got, err := handle.Execute(context.Background(), "bash", []string{"-lc", "echo ok"})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if got != "control-plane\n" {
		t.Fatalf("expected control-plane stdout, got %q", got)
	}
	if connectCalled {
		t.Fatal("did not expect envd connect when control-plane command endpoint succeeds")
	}
}

func TestSandboxHandleExecuteFallsBackToEnvdOnMissingCommandEndpoint(t *testing.T) {
	var server *httptest.Server
	var sawEnvd bool
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sandboxes/sb/commands":
			http.NotFound(w, r)
		case "/sandboxes/sb/connect":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID":       "sb",
				"clientID":        mustHost(t, server.URL),
				"domain":          "cube.app",
				"envdAccessToken": "envd-token",
			})
		case "/sandbox/sb/49983/process.Process/Start":
			sawEnvd = true
			if got := r.Header.Get("Content-Type"); got != "application/connect+json" {
				t.Fatalf("expected connect content-type, got %q", got)
			}
			if got := r.Header.Get("Connect-Protocol-Version"); got != "1" {
				t.Fatalf("expected connect protocol header, got %q", got)
			}
			if got := r.Header.Get("X-Access-Token"); got != "envd-token" {
				t.Fatalf("expected envd access token, got %q", got)
			}
			if got := r.Header.Get("Authorization"); got != "Basic "+base64.StdEncoding.EncodeToString([]byte("root:")) {
				t.Fatalf("expected root basic auth, got %q", got)
			}
			payload := readSingleConnectPayload(t, r)
			var req struct {
				Process struct {
					Cmd  string   `json:"cmd"`
					Args []string `json:"args"`
					Cwd  string   `json:"cwd"`
				} `json:"process"`
				Stdin bool `json:"stdin"`
			}
			if err := json.Unmarshal(payload, &req); err != nil {
				t.Fatalf("parse envd request: %v", err)
			}
			if req.Process.Cmd != "bash" || strings.Join(req.Process.Args, " ") != "-lc echo ok" || req.Process.Cwd != "/" || req.Stdin {
				t.Fatalf("unexpected envd process request: %#v", req)
			}
			writeEnvdFrames(w,
				envdEvent(`{"event":{"start":{"pid":123}}}`),
				envdEvent(fmt.Sprintf(`{"event":{"data":{"stdout":%q}}}`, base64.StdEncoding.EncodeToString([]byte("hello from envd\n")))),
				envdEvent(`{"event":{"end":{"exited":true,"status":"exit status 0"}}}`),
			)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	handle := testSandboxHandle(server.URL)
	got, err := handle.Execute(context.Background(), "bash", []string{"-lc", "echo ok"})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !sawEnvd {
		t.Fatal("expected envd fallback to be called")
	}
	if got != "hello from envd\n" {
		t.Fatalf("expected envd stdout, got %q", got)
	}
}

func TestParseEnvdProcessStreamReturnsStdoutAndExitError(t *testing.T) {
	var stream bytes.Buffer
	stream.Write(connectEnvelope([]byte(fmt.Sprintf(`{"event":{"data":{"stdout":%q}}}`, base64.StdEncoding.EncodeToString([]byte("partial\n"))))))
	stream.Write(connectEnvelope([]byte(fmt.Sprintf(`{"event":{"data":{"stderr":%q}}}`, base64.StdEncoding.EncodeToString([]byte("boom\n"))))))
	stream.Write(connectEnvelope([]byte(`{"event":{"end":{"exitCode":2,"exited":true,"status":"exit status 2","error":"exit status 2"}}}`)))
	stream.Write(connectEndFrame())

	stdout, err := parseEnvdProcessStream(&stream)
	if err == nil {
		t.Fatal("expected non-zero exit error")
	}
	if stdout != "partial\n" {
		t.Fatalf("expected stdout to be preserved, got %q", stdout)
	}
	if !strings.Contains(err.Error(), "exit 2") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected exit and stderr detail, got %v", err)
	}
}

func TestSandboxHandleExecuteEnvdRespectsConfiguredUser(t *testing.T) {
	t.Setenv("CUBE_ENVD_USER", "user")
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sandboxes/sb/commands":
			http.NotFound(w, r)
		case "/sandboxes/sb/connect":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sandboxID": "sb",
				"clientID":  mustHost(t, server.URL),
			})
		case "/sandbox/sb/49983/process.Process/Start":
			if got := r.Header.Get("Authorization"); got != "Basic "+base64.StdEncoding.EncodeToString([]byte("user:")) {
				t.Fatalf("expected configured user auth, got %q", got)
			}
			_ = readSingleConnectPayload(t, r)
			writeEnvdFrames(w, envdEvent(`{"event":{"end":{"exited":true,"status":"exit status 0"}}}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	handle := testSandboxHandle(server.URL)
	if _, err := handle.Execute(context.Background(), "true", nil); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
}

func TestSandboxHandleUploadWorkspaceClearsRemoteWorkspaceBeforeExtract(t *testing.T) {
	var scripts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sandboxes/sb/commands" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req struct {
			Cmd  string   `json:"cmd"`
			Args []string `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("parse command request: %v", err)
		}
		if req.Cmd == "bash" && len(req.Args) == 2 && req.Args[0] == "-lc" {
			scripts = append(scripts, req.Args[1])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"exit_code": 0,
			"stdout":    "",
			"stderr":    "",
		})
	}))
	defer server.Close()

	handle := testSandboxHandle(server.URL)
	if err := handle.UploadWorkspace(context.Background(), t.TempDir(), "/workspace"); err != nil {
		t.Fatalf("UploadWorkspace returned error: %v", err)
	}

	var extractScript string
	for _, script := range scripts {
		if strings.Contains(script, "tar -xzf") {
			extractScript = script
			break
		}
	}
	if extractScript == "" {
		t.Fatalf("expected upload to issue extract script, got %v", scripts)
	}
	decodeAt := strings.Index(extractScript, "base64 -d")
	clearAt := strings.Index(extractScript, "find '/workspace' -mindepth 1 -delete")
	extractAt := strings.Index(extractScript, "tar -xzf")
	if decodeAt < 0 || clearAt < 0 || extractAt < 0 {
		t.Fatalf("expected decode, remote clear, and extract in script, got %q", extractScript)
	}
	if !(decodeAt < clearAt && clearAt < extractAt) {
		t.Fatalf("expected remote workspace clear between decode and extract, got %q", extractScript)
	}
}

func TestArchiveDirectorySkipsDefaultIgnoredPaths(t *testing.T) {
	root := t.TempDir()
	writeSandboxArchiveFile(t, filepath.Join(root, "keep.txt"), "keep")
	writeSandboxArchiveFile(t, filepath.Join(root, ".gocache", "compiled.bin"), "cache")
	writeSandboxArchiveFile(t, filepath.Join(root, ".gomodcache", "module.zip"), "modcache")
	writeSandboxArchiveFile(t, filepath.Join(root, "memory-stores", "session-tree.json"), "state")
	writeSandboxArchiveFile(t, filepath.Join(root, "outputs", "report.md"), "output")
	writeSandboxArchiveFile(t, filepath.Join(root, "agent-hub.exe"), "binary")

	archive, err := archiveDirectory(root)
	if err != nil {
		t.Fatalf("archiveDirectory returned error: %v", err)
	}
	entries := archiveEntries(t, archive)
	if !entries["keep.txt"] {
		t.Fatalf("expected kept file in archive entries: %#v", entries)
	}
	for _, ignored := range []string{
		".gocache/compiled.bin",
		".gomodcache/module.zip",
		"memory-stores/session-tree.json",
		"outputs/report.md",
		"agent-hub.exe",
	} {
		if entries[ignored] {
			t.Fatalf("expected %s to be skipped, entries=%#v", ignored, entries)
		}
	}
}

func writeSandboxArchiveFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func archiveEntries(t *testing.T, archive []byte) map[string]bool {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	entries := map[string]bool{}
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return entries
		}
		if err != nil {
			t.Fatal(err)
		}
		entries[strings.TrimSuffix(header.Name, "/")] = true
	}
}

func testSandboxHandle(apiURL string) *SandboxHandle {
	return &SandboxHandle{
		ID: "sb",
		factory: &SandboxFactory{
			apiURL:     apiURL,
			apiKey:     "api-key",
			templateID: "tpl",
			httpClient: &http.Client{Timeout: 2 * time.Second},
		},
		createdAt: time.Now(),
	}
}

func mustHost(t *testing.T, rawURL string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	return parsed.Host
}

func readSingleConnectPayload(t *testing.T, r *http.Request) []byte {
	t.Helper()
	flag, payload, err := readConnectFrame(r.Body)
	if err != nil {
		t.Fatalf("read connect request frame: %v", err)
	}
	if flag != 0 {
		t.Fatalf("expected data frame flag 0, got %d", flag)
	}
	return payload
}

func envdEvent(jsonText string) []byte {
	return connectEnvelope([]byte(jsonText))
}

func writeEnvdFrames(w http.ResponseWriter, frames ...[]byte) {
	w.Header().Set("Content-Type", "application/connect+json")
	for _, frame := range frames {
		_, _ = w.Write(frame)
	}
	_, _ = w.Write(connectEndFrame())
}

func connectEndFrame() []byte {
	frame := connectEnvelope([]byte("{}"))
	frame[0] = 0x02
	return frame
}
