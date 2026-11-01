package fakeapi

import (
	"net/http"
	"slices"

	"github.com/transcript1-com/cli/internal/api"
)

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.findOwned(w, r)
	if j == nil {
		return
	}

	if s.failPoll(w, j) {
		return
	}

	s.poll(j)
	query := r.URL.Query()
	format := query.Get("format")
	if format == "" {
		format = "json"
	}

	if !slices.Contains([]string{"json", "text", "srt", "vtt"}, format) {
		writeError(w, http.StatusUnprocessableEntity, api.CodeInvalidRequest, "format must be json, text, srt or vtt", nil)
		return
	}

	lang := query.Get("translation_language")
	mode := query.Get("translation")
	if mode == "" {
		mode = "both"
	}

	if !slices.Contains([]string{"both", "only", "none"}, mode) {
		writeError(w, http.StatusUnprocessableEntity, api.CodeInvalidRequest, "translation must be both, only or none", nil)
		return
	}

	if lang != "" && !isLanguageCode(lang) {
		writeError(w, http.StatusUnprocessableEntity, api.CodeInvalidRequest, "translation_language must be a two-letter code", nil)
		return
	}

	s.advanceTranslations(j)
	picked := j.pickTranslation(lang)
	if j.status == api.StatusCompleted && lang != "" && s.TranslateNotFound > 0 {
		s.TranslateNotFound--
		picked = nil
	}

	if j.status == api.StatusCompleted && lang != "" && picked == nil {
		message := "No " + lang + " translation exists for this transcription"
		writeError(w, http.StatusNotFound, api.CodeTranslationNotFound, message, nil)
		return
	}

	view := j.buildView(picked, mode)
	if format == "json" {
		obj := s.serialize(j, true)
		view.decorate(j, obj)
		writeJSON(w, http.StatusOK, obj)

		return
	}

	if j.status == api.StatusCompleted {
		contentType, body := j.render(format, query.Get("timestamps") == "true", view)
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))

		return
	}

	status := http.StatusOK
	if !isTerminal(j.status) {
		status = http.StatusAccepted
	}

	obj := s.serialize(j, true)
	view.decorate(j, obj)
	writeJSON(w, status, obj)
}
