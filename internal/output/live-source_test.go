package output

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/transcript1-com/cli/internal/api"
	"github.com/transcript1-com/cli/internal/batch"
)

const liveRaw = `{"id":"tr_live","status":"completed","source":{"platform":"live","session_id":"lv_abc"},` +
	`"media":{"duration_seconds":125},"transcript_source":"live","language":"en","billed_credits":36,"future_field":1}`

func fetchLive(t *testing.T, opt batch.Options) batch.Result {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(liveRaw))
	}))
	t.Cleanup(srv.Close)

	return batch.Fetch(context.Background(), api.New(srv.URL, "t1_x"), "tr_live", opt, nil)
}

func TestGetLiveTranscription(t *testing.T) {
	res := fetchLive(t, batch.Options{NoWait: true, JSON: true})
	if res.Status != batch.Started || res.T == nil || res.T.Source.Platform != "live" {
		t.Fatalf("result %+v", res)
	}

	t.Run("get --json keeps the live source object", func(t *testing.T) {
		line, err := JSONLine(res)
		if err != nil {
			t.Fatal(err)
		}

		var obj struct {
			Source           map[string]string `json:"source"`
			TranscriptSource string            `json:"transcript_source"`
			FutureField      int               `json:"future_field"`
		}
		if err := json.Unmarshal(line, &obj); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}

		if obj.Source["platform"] != "live" || obj.Source["session_id"] != "lv_abc" || obj.TranscriptSource != "live" || obj.FutureField != 1 {
			t.Fatalf("line %q", line)
		}
	})

	t.Run("get names the transcription in progress and done lines", func(t *testing.T) {
		var buf bytes.Buffer
		r := NewReporter(&buf, Plain, 1, false)
		r.Event(batch.Event{Input: res.Input, Stage: batch.Transcribing})
		done := res
		done.Status = batch.Done
		r.Event(buildFinishEvent(0, res.Input, done))
		want := "[1/1] tr_live: transcribing\n[1/1] tr_live: done · 36 credits\n"
		if buf.String() != want {
			t.Fatalf("output = %q, want %q", buf.String(), want)
		}
	})
}
