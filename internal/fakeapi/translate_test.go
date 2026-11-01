package fakeapi

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func rawGet(t *testing.T, s *Server, path string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", s.URL+path, nil)
	req.Header.Set("Authorization", "Bearer "+s.Key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)

	return res.StatusCode, string(raw)
}

func TestTranslation(t *testing.T) {
	s := New(t)
	r := postLink(t, s, `{"url":"https://youtu.be/dQw4w9WgXcQ","translate_to":"de"}`)
	id := r.body["id"].(string)

	t.Run("reads a translate_to job with a translation object", func(t *testing.T) {
		got := call(t, "GET", s.URL+"/v1/transcriptions/"+id, s.Key, nil, nil)
		tr, _ := got.body["translation"].(map[string]any)
		if tr["language"] != "de" || tr["status"] != "completed" {
			t.Fatalf("got %v", got.body)
		}
	})

	t.Run("renders both lines in srt", func(t *testing.T) {
		code, body := rawGet(t, s, "/v1/transcriptions/"+id+"?format=srt&translation=both&translation_language=de")
		if code != 200 || !strings.Contains(body, "Welcome to the show.\n[de] Welcome to the show.\n") {
			t.Fatalf("got %d %q", code, body)
		}
	})

	t.Run("renders only the translation", func(t *testing.T) {
		_, body := rawGet(t, s, "/v1/transcriptions/"+id+"?format=text&translation=only&translation_language=de")
		if body != "[de] Welcome to the show.\n[de] Thanks for having me.\n" {
			t.Fatalf("got %q", body)
		}
	})

	t.Run("answers 404 for a language never requested", func(t *testing.T) {
		got := call(t, "GET", s.URL+"/v1/transcriptions/"+id+"?translation_language=fr", s.Key, nil, nil)
		if got.status != 404 || getError(got)["code"] != "translation_not_found" {
			t.Fatalf("got %d %v", got.status, got.body)
		}
	})

	t.Run("requests a translation with POST", func(t *testing.T) {
		got := call(t, "POST", s.URL+"/v1/transcriptions/"+id+"/translations", s.Key, nil, []byte(`{"language":"fr"}`))
		if got.status != 202 || got.body["status"] != "processing" {
			t.Fatalf("got %d %v", got.status, got.body)
		}

		got = call(t, "POST", s.URL+"/v1/transcriptions/"+id+"/translations", s.Key, nil, []byte(`{"language":"FRA"}`))
		if got.status != 422 {
			t.Fatalf("got %d %v", got.status, got.body)
		}
	})

	t.Run("answers 409 while the transcript is unfinished", func(t *testing.T) {
		q := postLink(t, s, `{"url":"https://youtu.be/9bZkp7q19f0"}`)
		got := call(t, "POST", s.URL+"/v1/transcriptions/"+q.body["id"].(string)+"/translations", s.Key, nil, []byte(`{"language":"de"}`))
		if got.status != 409 || getError(got)["code"] != "transcript_not_ready" {
			t.Fatalf("got %d %v", got.status, got.body)
		}
	})
}
