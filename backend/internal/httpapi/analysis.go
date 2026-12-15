package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"autoeda.local/backend/internal/analysis"
)

func (s *Server) analyze(w http.ResponseWriter, r *http.Request) {
	session, ok := s.authenticate(w, r, true)
	if !ok {
		return
	}
	query := r.URL.Query()
	delimiter := analysis.Delimiter(query.Get("delimiter"))
	view := query.Get("view")
	if !delimiter.Valid() || (view != "" && view != "preview") {
		problem(w, 400, "invalid_analysis_options", "Проверьте разделитель и режим ответа.")
		return
	}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "text/csv" || r.Header.Get("Content-Encoding") != "" {
		problem(w, 415, "media_type", "Ожидается CSV в кодировке UTF-8.")
		return
	}
	if r.ContentLength > analysis.MaxBytes {
		problem(w, 413, "file_too_large", "Максимальный размер файла — 10 МБ.")
		return
	}
	select {
	case s.analysis <- struct{}{}:
		s.metrics.analysisInflight.Inc()
		defer func() {
			s.metrics.analysisInflight.Dec()
			<-s.analysis
		}()
	default:
		w.Header().Set("Retry-After", "3")
		problem(w, 503, "analysis_busy", "Сервис занят анализом других файлов. Попробуйте ещё раз.")
		return
	}
	if !s.limit(w, r, "analysis-user", session.User.ID, 24, 5*time.Minute) {
		return
	}
	if err := s.db.TouchSession(r.Context(), session.Token.Hash()); err != nil {
		s.unavailable(w, r, err)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, analysis.MaxBytes))
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			problem(w, 413, "file_too_large", "Максимальный размер файла — 10 МБ.")
		} else {
			problem(w, 400, "upload_failed", "Не удалось прочитать файл до конца.")
		}
		return
	}
	dataset, err := analysis.ParseWithDelimiter(r.Context(), raw, delimiter)
	if err != nil {
		s.analysisError(w, r, err)
		return
	}
	report, err := analysis.Analyze(r.Context(), dataset)
	if err != nil {
		s.analysisError(w, r, err)
		return
	}
	var selectedDelimiter analysis.Delimiter
	if view == "preview" {
		dataset.Rows = previewRows(dataset.Rows)
		selectedDelimiter = dataset.Delimiter
	}
	send(w, 200, struct {
		Data      analysis.Dataset   `json:"data"`
		Report    analysis.Report    `json:"report"`
		Delimiter analysis.Delimiter `json:"delimiter,omitempty"`
	}{dataset, report, selectedDelimiter})

}

func previewRows(rows [][]string) [][]string {
	const maxRows = 20
	const maxBytes = 24 * 1024
	size := 0
	for i, row := range rows[:min(len(rows), maxRows)] {
		for _, cell := range row {
			size += len(cell) + 3
		}
		if size > maxBytes {
			return rows[:i]
		}
	}
	return rows[:min(len(rows), maxRows)]
}

func (s *Server) analysisError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid analysis.InputError
	if errors.As(err, &invalid) {
		problem(w, 422, "invalid_csv", invalid.Error())
		return
	}
	s.unavailable(w, r, err)
}
