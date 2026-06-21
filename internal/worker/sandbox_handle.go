package worker

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/workspaceignore"
)

// SandboxHandle represents a running CubeSandbox MicroVM.
type SandboxHandle struct {
	ID        string
	factory   *SandboxFactory
	createdAt time.Time
}

type SandboxConnectInfo struct {
	TemplateID       string `json:"templateID"`
	SandboxID        string `json:"sandboxID"`
	ClientID         string `json:"clientID"`
	EnvdVersion      string `json:"envdVersion"`
	Domain           string `json:"domain"`
	EnvdAccessToken  string `json:"envdAccessToken"`
	AccessToken      string `json:"accessToken"`
	SandboxAccessKey string `json:"sandboxAccessKey"`
}

// Execute runs a command inside the sandbox.
func (h *SandboxHandle) Execute(ctx context.Context, cmd string, args []string) (string, error) {
	stdout, fallback, err := h.executeViaControlPlane(ctx, cmd, args)
	if fallback {
		return h.executeViaEnvd(ctx, cmd, args)
	}
	return stdout, err
}

func (h *SandboxHandle) executeViaControlPlane(ctx context.Context, cmd string, args []string) (stdout string, fallback bool, err error) {
	body := map[string]any{
		"cmd":     cmd,
		"args":    args,
		"timeout": 120,
	}

	payload, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/sandboxes/%s/commands", h.factory.apiURL, h.ID)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", h.factory.apiKey)

	resp, err := h.factory.httpClient.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("exec in sandbox: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusNotFound {
			return "", true, nil
		}
		return "", false, fmt.Errorf("exec HTTP %d: %s", resp.StatusCode,
			string(respBody[:min(len(respBody), 300)]))
	}

	var er struct {
		ExitCode int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&er); err != nil {
		return "", false, fmt.Errorf("parse exec response: %w", err)
	}

	if er.ExitCode != 0 {
		return er.Stdout, false, fmt.Errorf("exit %d: %s", er.ExitCode, er.Stderr)
	}
	return er.Stdout, false, nil
}

func (h *SandboxHandle) executeViaEnvd(ctx context.Context, cmd string, args []string) (string, error) {
	info, err := h.Connect(ctx, 60)
	if err != nil {
		return "", fmt.Errorf("connect envd after missing exec endpoint: %w", err)
	}
	baseURL, err := h.envdBaseURL(info)
	if err != nil {
		return "", err
	}
	requestBody := map[string]any{
		"process": map[string]any{
			"cmd":  cmd,
			"args": args,
			"cwd":  "/",
			"envs": map[string]string{},
		},
		"stdin": false,
	}
	payload, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("marshal envd process request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(baseURL, "/")+"/process.Process/Start", bytes.NewReader(connectEnvelope(payload)))
	if err != nil {
		return "", fmt.Errorf("build envd process request: %w", err)
	}
	req.Header.Set("Content-Type", "application/connect+json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(envdUser()+":")))
	if token := h.envdAccessToken(info); token != "" {
		req.Header.Set("X-Access-Token", token)
	}

	resp, err := h.factory.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("exec in envd sandbox: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("envd exec HTTP %d: %s", resp.StatusCode, string(respBody[:min(len(respBody), 300)]))
	}
	return parseEnvdProcessStream(resp.Body)
}

func (h *SandboxHandle) envdBaseURL(info *SandboxConnectInfo) (string, error) {
	if raw := strings.TrimSpace(os.Getenv("CUBE_ENVD_BASE_URL")); raw != "" {
		return strings.TrimRight(raw, "/"), nil
	}
	apiURL, err := url.Parse(h.factory.apiURL)
	if err != nil {
		return "", fmt.Errorf("parse CubeSandbox API URL: %w", err)
	}
	scheme := apiURL.Scheme
	if scheme == "" {
		scheme = "http"
	}
	sandboxID := strings.TrimSpace(info.SandboxID)
	if sandboxID == "" {
		sandboxID = h.ID
	}
	if host := strings.TrimSpace(info.ClientID); host != "" {
		return fmt.Sprintf("%s://%s/sandbox/%s/49983", scheme, host, url.PathEscape(sandboxID)), nil
	}
	if info.Domain != "" {
		return fmt.Sprintf("%s://%s.%s:49983", scheme, sandboxID, strings.TrimPrefix(info.Domain, ".")), nil
	}
	if host := apiURL.Hostname(); host != "" {
		return fmt.Sprintf("%s://%s/sandbox/%s/49983", scheme, host, url.PathEscape(sandboxID)), nil
	}
	return "", fmt.Errorf("envd endpoint unavailable for sandbox %s", h.ID)
}

func (h *SandboxHandle) envdAccessToken(info *SandboxConnectInfo) string {
	for _, token := range []string{
		info.EnvdAccessToken,
		info.AccessToken,
		info.SandboxAccessKey,
		h.factory.apiKey,
	} {
		if strings.TrimSpace(token) != "" {
			return strings.TrimSpace(token)
		}
	}
	return ""
}

func envdUser() string {
	if user := strings.TrimSpace(os.Getenv("CUBE_ENVD_USER")); user != "" {
		return user
	}
	return "root"
}

func connectEnvelope(payload []byte) []byte {
	frame := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(payload)))
	copy(frame[5:], payload)
	return frame
}

func parseEnvdProcessStream(r io.Reader) (string, error) {
	var stdout strings.Builder
	var stderr strings.Builder
	exitCode := 0
	sawEnd := false
	endStatus := ""
	endError := ""

	for {
		flag, payload, err := readConnectFrame(r)
		if err == io.EOF {
			break
		}
		if err != nil {
			return stdout.String(), err
		}
		if flag&0x02 != 0 {
			if err := parseConnectEnd(payload); err != nil {
				return stdout.String(), err
			}
			break
		}

		var msg struct {
			Event struct {
				Data *struct {
					Stdout string `json:"stdout"`
					Stderr string `json:"stderr"`
					Pty    string `json:"pty"`
				} `json:"data"`
				End *struct {
					ExitCode *int   `json:"exitCode"`
					Exited   bool   `json:"exited"`
					Status   string `json:"status"`
					Error    string `json:"error"`
				} `json:"end"`
			} `json:"event"`
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(payload, &msg); err != nil {
			return stdout.String(), fmt.Errorf("parse envd process event: %w", err)
		}
		if msg.Error != nil {
			return stdout.String(), fmt.Errorf("envd process error %s: %s", msg.Error.Code, msg.Error.Message)
		}
		if msg.Event.Data != nil {
			stdout.WriteString(decodeEnvdBytes(msg.Event.Data.Stdout))
			stderr.WriteString(decodeEnvdBytes(msg.Event.Data.Stderr))
			stdout.WriteString(decodeEnvdBytes(msg.Event.Data.Pty))
		}
		if msg.Event.End != nil {
			sawEnd = true
			endStatus = msg.Event.End.Status
			endError = msg.Event.End.Error
			if msg.Event.End.ExitCode != nil {
				exitCode = *msg.Event.End.ExitCode
			} else if code, ok := parseExitStatus(msg.Event.End.Status); ok {
				exitCode = code
			}
		}
	}

	if !sawEnd {
		return stdout.String(), fmt.Errorf("envd process stream ended without exit event")
	}
	if exitCode != 0 || endError != "" {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(endError)
		}
		if detail == "" {
			detail = strings.TrimSpace(endStatus)
		}
		return stdout.String(), fmt.Errorf("exit %d: %s", exitCode, detail)
	}
	return stdout.String(), nil
}

func readConnectFrame(r io.Reader) (byte, []byte, error) {
	var header [5]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return 0, nil, io.EOF
		}
		return 0, nil, fmt.Errorf("read connect frame header: %w", err)
	}
	length := binary.BigEndian.Uint32(header[1:5])
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return header[0], nil, fmt.Errorf("read connect frame payload: %w", err)
	}
	return header[0], payload, nil
}

func parseConnectEnd(payload []byte) error {
	if len(bytes.TrimSpace(payload)) == 0 || string(bytes.TrimSpace(payload)) == "{}" {
		return nil
	}
	var msg struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(payload, &msg); err != nil {
		return fmt.Errorf("parse connect end stream: %w", err)
	}
	if msg.Error != nil {
		return fmt.Errorf("envd stream error %s: %s", msg.Error.Code, msg.Error.Message)
	}
	return nil
}

func decodeEnvdBytes(v string) string {
	if v == "" {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return v
	}
	return string(decoded)
}

func parseExitStatus(status string) (int, bool) {
	fields := strings.Fields(status)
	if len(fields) >= 3 && fields[0] == "exit" && fields[1] == "status" {
		code, err := strconv.Atoi(fields[2])
		return code, err == nil
	}
	return 0, false
}

// IsAlive checks if the sandbox is still running.
func (h *SandboxHandle) IsAlive(ctx context.Context) bool {
	url := fmt.Sprintf("%s/sandboxes/%s", h.factory.apiURL, h.ID)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("X-API-Key", h.factory.apiKey)
	resp, err := h.factory.httpClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// Destroy terminates and cleans up the sandbox.
func (h *SandboxHandle) Destroy() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := fmt.Sprintf("%s/sandboxes/%s", h.factory.apiURL, h.ID)
	req, _ := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	req.Header.Set("X-API-Key", h.factory.apiKey)

	resp, err := h.factory.httpClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()

	lifetime := time.Since(h.createdAt)
	log.Printf("[sandbox-factory] destroyed %s (lifetime: %v)", h.ID, lifetime.Round(time.Second))
}

func (h *SandboxHandle) Connect(ctx context.Context, timeoutSeconds int) (*SandboxConnectInfo, error) {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 60
	}
	body := map[string]any{"timeout": timeoutSeconds}
	payload, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/sandboxes/%s/connect", h.factory.apiURL, h.ID)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", h.factory.apiKey)

	resp, err := h.factory.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connect sandbox: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("connect HTTP %d: %s", resp.StatusCode, string(respBody[:min(len(respBody), 300)]))
	}

	var info SandboxConnectInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("parse connect response: %w", err)
	}
	return &info, nil
}

func (h *SandboxHandle) UploadWorkspace(ctx context.Context, localDir, remoteDir string) error {
	if strings.TrimSpace(localDir) == "" || strings.TrimSpace(remoteDir) == "" {
		return nil
	}
	archive, err := archiveDirectory(localDir)
	if err != nil {
		return fmt.Errorf("archive workspace: %w", err)
	}
	payload := base64.StdEncoding.EncodeToString(archive)
	b64Path := "/tmp/agent-hub-workspace.tgz.b64"
	tgzPath := "/tmp/agent-hub-workspace.tgz"

	if _, err := h.Execute(ctx, "bash", []string{"-lc", fmt.Sprintf("rm -f %s %s && mkdir -p %s && : > %s",
		shellQuoteForBash(b64Path),
		shellQuoteForBash(tgzPath),
		shellQuoteForBash(remoteDir),
		shellQuoteForBash(b64Path),
	)}); err != nil {
		return fmt.Errorf("prepare remote workspace upload: %w", err)
	}

	const chunkSize = 48 * 1024
	for start := 0; start < len(payload); start += chunkSize {
		end := start + chunkSize
		if end > len(payload) {
			end = len(payload)
		}
		chunk := payload[start:end]
		if _, err := h.Execute(ctx, "bash", []string{"-lc", fmt.Sprintf("printf %%s %s >> %s",
			shellQuoteForBash(chunk),
			shellQuoteForBash(b64Path),
		)}); err != nil {
			return fmt.Errorf("upload workspace chunk: %w", err)
		}
	}

	if _, err := h.Execute(ctx, "bash", []string{"-lc", fmt.Sprintf("base64 -d %s > %s && find %s -mindepth 1 -delete && tar -xzf %s -C %s",
		shellQuoteForBash(b64Path),
		shellQuoteForBash(tgzPath),
		shellQuoteForBash(remoteDir),
		shellQuoteForBash(tgzPath),
		shellQuoteForBash(remoteDir),
	)}); err != nil {
		return fmt.Errorf("extract remote workspace: %w", err)
	}
	return nil
}

func (h *SandboxHandle) DownloadWorkspace(ctx context.Context, remoteDir, localDir string) error {
	if strings.TrimSpace(localDir) == "" || strings.TrimSpace(remoteDir) == "" {
		return nil
	}
	output, err := h.Execute(ctx, "bash", []string{"-lc", fmt.Sprintf("tmp=$(mktemp /tmp/agent-hub-download-XXXXXX.tgz) && tar -czf \"$tmp\" -C %s . && base64 \"$tmp\" | tr -d '\\n' && rm -f \"$tmp\"",
		shellQuoteForBash(remoteDir),
	)})
	if err != nil {
		return fmt.Errorf("download remote workspace archive: %w", err)
	}
	archive, err := base64.StdEncoding.DecodeString(strings.TrimSpace(output))
	if err != nil {
		return fmt.Errorf("decode remote workspace archive: %w", err)
	}
	if err := os.RemoveAll(localDir); err != nil {
		return fmt.Errorf("clear local workspace: %w", err)
	}
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return fmt.Errorf("create local workspace: %w", err)
	}
	if err := extractArchive(archive, localDir); err != nil {
		return fmt.Errorf("extract local workspace: %w", err)
	}
	return nil
}

func archiveDirectory(root string) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if workspaceignore.MatchDefault(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if info.IsDir() {
			header.Name += "/"
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func extractArchive(archive []byte, dst string) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(header.Name))
		rel, err := filepath.Rel(dst, target)
		if err != nil {
			return err
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("tar entry escapes destination: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(header.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
}

func shellQuoteForBash(v string) string {
	v = strings.ReplaceAll(v, "'", "'\"'\"'")
	return "'" + v + "'"
}
