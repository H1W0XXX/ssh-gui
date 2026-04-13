package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

func (s *Server) handleFSDownload(w http.ResponseWriter, r *http.Request) {
	hostID := r.URL.Query().Get("host")
	path := r.URL.Query().Get("path")
	if hostID == "" || path == "" {
		writeError(w, http.StatusBadRequest, "缺少 host 或 path 参数")
		return
	}

	stream, err := s.deps.FSService.Download(context.Background(), hostID, path)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer stream.Close()

	w.Header().Set("Content-Type", stream.GetContentType())
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(stream.GetFileName()))
	_, _ = io.Copy(w, stream.GetReader())
}

func (s *Server) handleFSUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := r.ParseMultipartForm(128 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "上传请求无效")
		return
	}

	hostID := r.FormValue("host")
	dstDir := r.FormValue("dstDir")
	relativePath := r.FormValue("relativePath")
	if hostID == "" || dstDir == "" || relativePath == "" {
		writeError(w, http.StatusBadRequest, "缺少 host、dstDir 或 relativePath 参数")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "缺少上传文件")
		return
	}
	defer file.Close()

	if err := s.deps.FSService.Upload(context.Background(), hostID, dstDir, relativePath, file); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"uploaded": true})
}
