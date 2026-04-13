package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

func (s *Server) handleContainerFSList(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	containerName := r.URL.Query().Get("container")
	targetPath := r.URL.Query().Get("path")
	if hostID == "" || containerName == "" || targetPath == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、container 或 path 参数")
		return
	}

	listing, err := s.deps.ContainerFSService.ListDir(context.Background(), hostID, containerName, targetPath)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, listing)
}

func (s *Server) handleContainerFSRead(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	containerName := r.URL.Query().Get("container")
	targetPath := r.URL.Query().Get("path")
	if hostID == "" || containerName == "" || targetPath == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、container 或 path 参数")
		return
	}

	content, err := s.deps.ContainerFSService.ReadFile(context.Background(), hostID, containerName, targetPath)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, content)
}

func (s *Server) handleContainerFSInspect(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	containerName := r.URL.Query().Get("container")
	targetPath := r.URL.Query().Get("path")
	if hostID == "" || containerName == "" || targetPath == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、container 或 path 参数")
		return
	}

	info, err := s.deps.ContainerFSService.InspectPath(context.Background(), hostID, containerName, targetPath)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleContainerFSDownload(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	containerName := r.URL.Query().Get("container")
	targetPath := r.URL.Query().Get("path")
	if hostID == "" || containerName == "" || targetPath == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、container 或 path 参数")
		return
	}

	stream, err := s.deps.ContainerFSService.Download(context.Background(), hostID, containerName, targetPath)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer stream.Close()

	w.Header().Set("Content-Type", stream.GetContentType())
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(stream.GetFileName()))
	_, _ = io.Copy(w, stream.GetReader())
}

func (s *Server) handleContainerFSUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "上传请求无效")
		return
	}

	hostID := r.FormValue("host")
	containerName := r.FormValue("container")
	dstDir := r.FormValue("dstDir")
	if hostID == "" || containerName == "" || dstDir == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、container 或 dstDir 参数")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "缺少上传文件")
		return
	}
	defer file.Close()

	if err := s.deps.ContainerFSService.UploadFile(context.Background(), hostID, containerName, dstDir, header.Filename, file, header.Size); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"uploaded": true})
}
