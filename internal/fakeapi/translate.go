package fakeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/transcript1-com/cli/internal/api"
)

var languageCode = regexp.MustCompile(`^[a-z]{2}$`)

type translation struct {
	language string
	status   string
	err      string
	reads    int
}

type translationView struct {
	tr   *translation
	mode string
}

func isLanguageCode(code string) bool {
	return languageCode.MatchString(code)
}

func translated(text, lang string) string {
	return "[" + lang + "] " + text
}

func (j *job) findTranslation(lang string) *translation {
	for _, t := range j.translations {
		if t.language == lang {
			return t
		}
	}

	return nil
}

// the requested language, else the translate_to one, else the newest
func (j *job) pickTranslation(lang string) *translation {
	if lang != "" {
		return j.findTranslation(lang)
	}

	if j.translateTo != "" {
		if t := j.findTranslation(j.translateTo); t != nil {
			return t
		}
	}

	if len(j.translations) == 0 {
		return nil
	}

	return j.translations[len(j.translations)-1]
}

// a translation takes TranslatePolls reads once the transcript is done
func (s *Server) shouldFail(j *job) bool {
	if s.TranslateFail == "" {
		return false
	}

	return len(s.TranslateFailVideos) == 0 || slices.Contains(s.TranslateFailVideos, j.videoID)
}

func (s *Server) advanceTranslations(j *job) {
	if j.status != api.StatusCompleted {
		return
	}

	if j.translateTo != "" && j.findTranslation(j.translateTo) == nil {
		j.translations = append(j.translations, &translation{language: j.translateTo, status: api.TranslationProcessing})
	}

	for _, t := range j.translations {
		if t.status != api.TranslationProcessing {
			continue
		}

		t.reads++
		if t.reads < max(s.TranslatePolls, 1) {
			continue
		}

		t.status = api.TranslationCompleted
		if s.shouldFail(j) {
			t.status = api.TranslationFailed
			t.err = s.TranslateFail
		}
	}
}

func buildTranslationInfo(t *translation) map[string]any {
	info := map[string]any{"language": t.language, "status": t.status}
	if t.err != "" {
		info["error"] = t.err
	}

	return info
}

func (j *job) buildView(picked *translation, mode string) *translationView {
	if mode == "none" {
		return &translationView{}
	}

	if picked == nil || picked.status != api.TranslationCompleted {
		return &translationView{}
	}

	return &translationView{tr: picked, mode: mode}
}

func (v *translationView) body(_ int, seg segment) string {
	if v == nil || v.tr == nil {
		return seg.text
	}

	text := translated(seg.text, v.tr.language)
	if v.mode == "only" {
		return text
	}

	return seg.text + "\n" + text
}

func (v *translationView) decorate(j *job, obj map[string]any) {
	var info any
	picked := v.tr
	if picked == nil {
		picked = j.pickTranslation("")
	}

	if picked != nil && j.status == api.StatusCompleted {
		info = buildTranslationInfo(picked)
	}

	obj["translation"] = info
	list := make([]map[string]any, 0, len(j.translations))
	for _, t := range j.translations {
		list = append(list, buildTranslationInfo(t))
	}

	if j.status == api.StatusCompleted && j.translateTo != "" && j.findTranslation(j.translateTo) == nil {
		list = append(list, map[string]any{"language": j.translateTo, "status": api.TranslationProcessing})
	}

	obj["translations"] = list
	if v.tr == nil {
		return
	}

	v.rewriteTranscript(obj)
}

func (v *translationView) rewriteTranscript(obj map[string]any) {
	transcript, ok := obj["transcript"].(map[string]any)
	if !ok {
		return
	}

	rows, _ := transcript["segments"].([]map[string]any)
	texts := make([]string, 0, len(rows))
	for _, row := range rows {
		text, _ := row["text"].(string)
		out := translated(text, v.tr.language)
		if v.mode == "only" {
			row["text"] = out
		} else {
			row["translation"] = out
		}

		texts = append(texts, out)
	}

	if v.mode == "only" {
		transcript["text"] = strings.Join(texts, " ")
	}
}

type translateBody struct {
	Language any `json:"language"`
}

func (s *Server) translate(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.findOwned(w, r)
	if j == nil {
		return
	}

	var body translateBody
	raw, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(raw, &body)
	lang, _ := body.Language.(string)
	if !isLanguageCode(lang) {
		writeError(w, http.StatusUnprocessableEntity, api.CodeInvalidRequest, "language must be a two-letter code", nil)
		return
	}

	if j.status != api.StatusCompleted {
		writeError(w, http.StatusConflict, api.CodeTranscriptNotReady, "Transcript is not ready", nil)
		return
	}

	t := j.findTranslation(lang)
	switch {
	case t == nil:
		t = &translation{language: lang, status: api.TranslationProcessing}
		j.translations = append(j.translations, t)
	case t.status == api.TranslationFailed:
		t.status, t.err, t.reads = api.TranslationProcessing, "", 0
	}

	writeJSON(w, http.StatusAccepted, map[string]any{"transcription_id": j.id, "language": lang, "status": t.status})
}
