package fsx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"sshgui/internal/execx"
	"sshgui/internal/model"
	"sshgui/internal/sshcore"
)

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type Service struct {
	hosts      HostGetter
	runner     *execx.Runner
	scriptsDir string
}

func NewService(hosts HostGetter, runner *execx.Runner, scriptsDir string) *Service {
	return &Service{
		hosts:      hosts,
		runner:     runner,
		scriptsDir: scriptsDir,
	}
}

type DownloadStream struct {
	FileName    string
	ContentType string
	Reader      io.ReadCloser
	Closer      func() error
}

func (s *DownloadStream) GetReader() io.ReadCloser {
	return s.Reader
}

func (s *DownloadStream) GetFileName() string {
	return s.FileName
}

func (s *DownloadStream) GetContentType() string {
	return s.ContentType
}

func (s *DownloadStream) Close() error {
	if s.Closer != nil {
		return s.Closer()
	}
	if s.Reader != nil {
		return s.Reader.Close()
	}
	return nil
}

func (s *Service) ListDir(ctx context.Context, hostID, path string) (model.DirectoryListing, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.DirectoryListing{}, err
	}

	res, err := s.runner.RunPythonScript(ctx, host, filepath.Join(s.scriptsDir, "list_dir.py"), path)
	if err != nil {
		return model.DirectoryListing{}, err
	}
	if res.ExitCode != 0 {
		return model.DirectoryListing{}, friendlyRemotePathError("列目录", path, res.Stderr)
	}

	var listing model.DirectoryListing
	if err := json.Unmarshal([]byte(res.Stdout), &listing); err != nil {
		return model.DirectoryListing{}, fmt.Errorf("decode list dir: %w", err)
	}
	listing.HostID = hostID
	return listing, nil
}

func (s *Service) ReadFile(ctx context.Context, hostID, path string) (model.FileContent, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.FileContent{}, err
	}

	res, err := s.runner.RunPythonScript(ctx, host, filepath.Join(s.scriptsDir, "read_file.py"), path)
	if err != nil {
		return model.FileContent{}, err
	}
	if res.ExitCode != 0 {
		return model.FileContent{}, friendlyRemotePathError("读文件", path, res.Stderr)
	}

	var content model.FileContent
	if err := json.Unmarshal([]byte(res.Stdout), &content); err != nil {
		return model.FileContent{}, fmt.Errorf("decode file content: %w", err)
	}
	content.HostID = hostID
	return content, nil
}

func (s *Service) StatPath(ctx context.Context, hostID, targetPath string) (model.FileEntry, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.FileEntry{}, err
	}

	res, err := s.runner.RunPythonScript(ctx, host, filepath.Join(s.scriptsDir, "stat_path.py"), targetPath)
	if err != nil {
		return model.FileEntry{}, err
	}
	if res.ExitCode != 0 {
		return model.FileEntry{}, friendlyRemotePathError("检查路径", targetPath, res.Stderr)
	}

	var entry model.FileEntry
	if err := json.Unmarshal([]byte(res.Stdout), &entry); err != nil {
		return model.FileEntry{}, fmt.Errorf("decode stat path: %w", err)
	}
	return entry, nil
}

func (s *Service) Download(ctx context.Context, hostID, targetPath string) (*DownloadStream, error) {
	_ = ctx
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return nil, err
	}

	entry, err := s.StatPath(ctx, hostID, targetPath)
	if err != nil {
		return nil, err
	}

	client, err := sshcore.Dial(host)
	if err != nil {
		return nil, err
	}
	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return nil, err
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return nil, err
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return nil, err
	}

	script := "download_file.py"
	fileName := entry.Name
	contentType := "application/octet-stream"
	if entry.IsDir {
		script = "download_dir.py"
		fileName = entry.Name + ".tar.gz"
		contentType = "application/gzip"
	}

	command := "python3 -c " + shellQuote(string(mustReadScript(filepath.Join(s.scriptsDir, script)))) + " " + shellQuote(targetPath)
	if err := session.Start("sh -c " + shellQuote(command)); err != nil {
		_ = session.Close()
		_ = client.Close()
		return nil, err
	}

	reader := &sessionReader{
		reader:  stdout,
		stderr:  stderr,
		session: session,
		client:  client,
	}
	return &DownloadStream{
		FileName:    fileName,
		ContentType: contentType,
		Reader:      reader,
		Closer:      reader.Close,
	}, nil
}

func (s *Service) Upload(ctx context.Context, hostID, dstDir, relativePath string, src io.Reader) error {
	_ = ctx
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return err
	}

	if dstDir == "" {
		dstDir = "/"
	}
	relativePath = strings.TrimSpace(relativePath)
	if relativePath == "" {
		return fmt.Errorf("relativePath is required")
	}
	cleanRelative := path.Clean("/" + strings.ReplaceAll(relativePath, "\\", "/"))
	cleanRelative = strings.TrimPrefix(cleanRelative, "/")

	client, err := sshcore.Dial(host)
	if err != nil {
		return err
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	stdin, err := session.StdinPipe()
	if err != nil {
		return err
	}
	stderr, err := session.StderrPipe()
	if err != nil {
		return err
	}

	command := "python3 -c " + shellQuote(string(mustReadScript(filepath.Join(s.scriptsDir, "upload_file.py")))) +
		" " + shellQuote(dstDir) + " " + shellQuote(cleanRelative)
	if err := session.Start("sh -c " + shellQuote(command)); err != nil {
		return err
	}

	if _, err := io.Copy(stdin, src); err != nil {
		_ = stdin.Close()
		return err
	}
	_ = stdin.Close()

	stderrBytes, _ := io.ReadAll(stderr)
	if err := session.Wait(); err != nil {
		return fmt.Errorf("remote upload failed: %w %s", err, strings.TrimSpace(string(stderrBytes)))
	}
	return nil
}

func mustReadScript(scriptPath string) []byte {
	data, err := os.ReadFile(scriptPath)
	if err != nil {
		panic(err)
	}
	return data
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}

func friendlyRemotePathError(action, targetPath, stderr string) error {
	message := strings.TrimSpace(stderr)
	if message == "" {
		return fmt.Errorf("%s失败：%s", action, targetPath)
	}

	lower := strings.ToLower(message)
	switch {
	case strings.Contains(message, "FileNotFoundError"):
		return fmt.Errorf("%s失败：路径不存在 %s", action, targetPath)
	case strings.Contains(message, "PermissionError"):
		return fmt.Errorf("%s失败：没有权限访问 %s", action, targetPath)
	case strings.Contains(lower, "not a directory"):
		return fmt.Errorf("%s失败：目标不是目录 %s", action, targetPath)
	case strings.Contains(lower, "is a directory"):
		return fmt.Errorf("%s失败：目标是目录 %s", action, targetPath)
	}

	lines := strings.Split(message, "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if last == "" {
		last = message
	}
	return fmt.Errorf("%s失败：%s", action, last)
}

type sessionReader struct {
	reader  io.Reader
	stderr  io.Reader
	session interface {
		Wait() error
		Close() error
	}
	client interface {
		Close() error
	}
	once sync.Once
}

func (r *sessionReader) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func (r *sessionReader) Close() error {
	var closeErr error
	r.once.Do(func() {
		if r.stderr != nil {
			_, _ = io.Copy(io.Discard, r.stderr)
		}
		if err := r.session.Wait(); err != nil {
			closeErr = err
		}
		if err := r.session.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
		if err := r.client.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	})
	return closeErr
}
