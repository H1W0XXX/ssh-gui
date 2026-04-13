package containerfs

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"sshgui/internal/execx"
	"sshgui/internal/model"
	"sshgui/internal/sshcore"
)

const largeFileThreshold = 100 * 1024 * 1024

type HostGetter interface {
	GetHost(id string) (model.Host, error)
}

type Service struct {
	hosts  HostGetter
	runner *execx.Runner
}

type DownloadStream struct {
	FileName    string
	ContentType string
	Reader      io.ReadCloser
	Closer      func() error
}

func NewService(hosts HostGetter, runner *execx.Runner) *Service {
	return &Service{
		hosts:  hosts,
		runner: runner,
	}
}

func (s *Service) ListDir(ctx context.Context, hostID, containerName, targetPath string) (model.DirectoryListing, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.DirectoryListing{}, err
	}

	result, err := s.runner.Run(ctx, host, buildListDirCommand(containerName, targetPath))
	if err != nil {
		return model.DirectoryListing{}, err
	}
	if result.ExitCode != 0 {
		return model.DirectoryListing{}, fmt.Errorf(strings.TrimSpace(result.Stderr))
	}

	entries := make([]model.FileEntry, 0)
	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		size, _ := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		entryPath := path.Join(targetPath, parts[0])
		if targetPath == "/" {
			entryPath = "/" + parts[0]
		}
		entries = append(entries, model.FileEntry{
			Name:  parts[0],
			Path:  entryPath,
			IsDir: parts[1] == "dir",
			Size:  size,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return model.DirectoryListing{
		HostID:  hostID,
		Path:    targetPath,
		Entries: entries,
	}, nil
}

func (s *Service) ReadFile(ctx context.Context, hostID, containerName, targetPath string) (model.FileContent, error) {
	info, err := s.InspectPath(ctx, hostID, containerName, targetPath)
	if err != nil {
		return model.FileContent{}, err
	}
	if !info.Exists {
		return model.FileContent{}, fmt.Errorf("container path not found")
	}
	if info.IsDir {
		return model.FileContent{}, fmt.Errorf("目录不能直接预览")
	}

	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.FileContent{}, err
	}

	result, err := s.runner.Run(ctx, host, buildReadFileCommand(containerName, targetPath))
	if err != nil {
		return model.FileContent{}, err
	}
	if result.ExitCode != 0 {
		return model.FileContent{}, fmt.Errorf(strings.TrimSpace(result.Stderr))
	}

	content := result.Stdout
	if info.SizeBytes > 256*1024 {
		content += "\n\n[仅预览前 256KB 内容]"
	}
	return model.FileContent{
		HostID:  hostID,
		Path:    targetPath,
		Content: content,
	}, nil
}

func (s *Service) InspectPath(ctx context.Context, hostID, containerName, targetPath string) (model.ContainerPathInfo, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return model.ContainerPathInfo{}, err
	}

	result, err := s.runner.Run(ctx, host, buildInspectCommand(containerName, targetPath))
	if err != nil {
		return model.ContainerPathInfo{}, err
	}
	if result.ExitCode != 0 {
		return model.ContainerPathInfo{}, fmt.Errorf(strings.TrimSpace(result.Stderr))
	}

	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	if len(lines) < 4 {
		return model.ContainerPathInfo{}, fmt.Errorf("unexpected inspect output")
	}

	sizeBytes, _ := strconv.ParseInt(strings.TrimSpace(lines[3]), 10, 64)
	info := model.ContainerPathInfo{
		HostID:    hostID,
		Container: containerName,
		Path:      targetPath,
		Name:      path.Base(strings.TrimRight(targetPath, "/")),
		Exists:    strings.TrimSpace(lines[0]) == "1",
		IsDir:     strings.TrimSpace(lines[1]) == "dir",
		SizeBytes: sizeBytes,
	}
	if info.Name == "." || info.Name == "/" || info.Name == "" {
		info.Name = "download"
	}
	if info.SizeBytes > largeFileThreshold {
		info.WarnLarge = true
		info.WarnMessage = "该文件或目录超过 100MB，确认后再传输。"
	}
	return info, nil
}

func (s *Service) Download(ctx context.Context, hostID, containerName, targetPath string) (*DownloadStream, error) {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return nil, err
	}

	info, err := s.InspectPath(ctx, hostID, containerName, targetPath)
	if err != nil {
		return nil, err
	}
	if !info.Exists {
		return nil, fmt.Errorf("container path not found")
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

	var command string
	fileName := info.Name
	contentType := "application/octet-stream"
	if info.IsDir {
		command = buildDockerCpDownloadCommand(containerName, targetPath)
		fileName += ".tar"
		contentType = "application/x-tar"
	} else {
		command = buildCatDownloadCommand(containerName, targetPath)
	}

	if err := session.Start("sh -c " + shellQuote(command)); err != nil {
		_ = session.Close()
		_ = client.Close()
		return nil, err
	}

	reader := &streamReader{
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

func (s *Service) UploadFile(ctx context.Context, hostID, containerName, dstDir, fileName string, src io.Reader, size int64) error {
	host, err := s.hosts.GetHost(hostID)
	if err != nil {
		return err
	}
	_ = ctx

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

	if err := session.Start("sh -c " + shellQuote(buildDockerCpUploadCommand(containerName, dstDir))); err != nil {
		return err
	}

	tw := tar.NewWriter(stdin)
	header := &tar.Header{
		Name:    filepath.Base(fileName),
		Mode:    0o644,
		Size:    size,
		ModTime: now(),
	}
	if err := tw.WriteHeader(header); err != nil {
		_ = stdin.Close()
		return err
	}
	if _, err := io.Copy(tw, src); err != nil {
		_ = stdin.Close()
		return err
	}
	if err := tw.Close(); err != nil {
		_ = stdin.Close()
		return err
	}
	_ = stdin.Close()

	stderrBytes, _ := io.ReadAll(stderr)
	if err := session.Wait(); err != nil {
		return fmt.Errorf("container upload failed: %w %s", err, strings.TrimSpace(string(stderrBytes)))
	}
	return nil
}

func (s *Service) BuildExecCommand(containerName string) string {
	quoted := shellQuote(containerName)
	return strings.Join([]string{
		fmt.Sprintf("docker exec -it %s /bin/bash -il 2>/dev/null", quoted),
		fmt.Sprintf("docker exec -it %s bash -il 2>/dev/null", quoted),
		fmt.Sprintf("docker exec -it %s /bin/ash -il 2>/dev/null", quoted),
		fmt.Sprintf("docker exec -it %s ash -il 2>/dev/null", quoted),
		fmt.Sprintf("docker exec -it %s /bin/sh -i", quoted),
		fmt.Sprintf("docker exec -it %s sh -i", quoted),
	}, " || ")
}

func (s *DownloadStream) GetReader() io.ReadCloser { return s.Reader }
func (s *DownloadStream) GetFileName() string      { return s.FileName }
func (s *DownloadStream) GetContentType() string   { return s.ContentType }
func (s *DownloadStream) Close() error {
	if s.Closer != nil {
		return s.Closer()
	}
	if s.Reader != nil {
		return s.Reader.Close()
	}
	return nil
}

type streamReader struct {
	reader  io.Reader
	stderr  io.Reader
	session *ssh.Session
	client  *ssh.Client
	closed  bool
}

func (r *streamReader) Read(p []byte) (int, error) { return r.reader.Read(p) }

func (r *streamReader) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	if r.stderr != nil {
		_, _ = io.Copy(io.Discard, r.stderr)
	}
	waitErr := r.session.Wait()
	closeErr := r.session.Close()
	clientErr := r.client.Close()
	if waitErr != nil {
		return waitErr
	}
	if closeErr != nil {
		return closeErr
	}
	return clientErr
}

func buildInspectCommand(containerName, targetPath string) string {
	return buildDockerShellCommand(
		containerName,
		`p="$1"; if [ -d "$p" ]; then echo 1; echo dir; echo "$(basename "$p")"; du -sk "$p" | awk '{print $1 * 1024}'; elif [ -e "$p" ]; then echo 1; echo file; echo "$(basename "$p")"; wc -c < "$p"; else echo 0; echo missing; echo ""; echo 0; fi`,
		targetPath,
	)
}

func buildListDirCommand(containerName, targetPath string) string {
	return buildDockerShellCommand(
		containerName,
		`p="$1"; [ -d "$p" ] || { echo "path is not a directory" >&2; exit 2; }; for item in "$p"/.[!.]* "$p"/..?* "$p"/*; do [ -e "$item" ] || continue; name=$(basename "$item"); if [ -d "$item" ]; then kind=dir; size=0; else kind=file; size=$(wc -c < "$item" 2>/dev/null || printf 0); fi; printf '%s\t%s\t%s\n' "$name" "$kind" "$size"; done`,
		targetPath,
	)
}

func buildReadFileCommand(containerName, targetPath string) string {
	return buildDockerShellCommand(
		containerName,
		`p="$1"; [ -f "$p" ] || { echo "path is not a file" >&2; exit 2; }; dd if="$p" bs=4096 count=64 2>/dev/null`,
		targetPath,
	)
}

func buildDockerCpDownloadCommand(containerName, targetPath string) string {
	return fmt.Sprintf("docker cp %s:%s -", shellQuote(containerName), shellQuote(targetPath))
}

func buildCatDownloadCommand(containerName, targetPath string) string {
	return buildDockerShellCommand(containerName, `cat "$1"`, targetPath)
}

func buildDockerCpUploadCommand(containerName, dstDir string) string {
	return fmt.Sprintf("docker exec %s sh -lc %s && docker cp - %s:%s",
		shellQuote(containerName),
		shellQuote("mkdir -p "+shellQuote(dstDir)),
		shellQuote(containerName),
		shellQuote(dstDir),
	)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}

func buildDockerShellCommand(containerName, script string, args ...string) string {
	command := fmt.Sprintf("docker exec %s sh -lc %s", shellQuote(containerName), shellQuote(script))
	for _, arg := range args {
		command += " sh " + shellQuote(arg)
	}
	return command
}

func now() time.Time {
	return time.Now()
}
