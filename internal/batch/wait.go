package batch

import (
	"context"
	"slices"
	"time"

	"github.com/transcript1-com/cli/internal/api"
)

const (
	minPollGap   = 2 * time.Second
	firstBackoff = 2 * time.Second
	maxBackoff   = 30 * time.Second
)

func shouldAnnounce(announced bool, t *api.Transcription) bool {
	if announced {
		return false
	}

	return isWorking(t)
}

func (r *runner) wait(ctx context.Context, t *api.Transcription) (*api.Transcription, error) {
	announced := false
	outage := 0
	missing := 0
	var asked time.Time
	for {
		if shouldAnnounce(announced, t) {
			announced = true
			r.send(Transcribing)
		}

		if r.isSettled(t) {
			return t, nil
		}

		if err := r.pace(ctx, asked); err != nil {
			return t, err
		}

		asked = time.Now()
		next, err := r.c.GetTranslated(ctx, t.ID, waitSeconds, r.query())
		if r.isPending(err, &missing) {
			asked = time.Now()
			continue
		}

		if err != nil {
			outage, err = r.reconnect(ctx, err, outage)
			if err != nil {
				return t, r.wrapTranslationErr(err, t.ID)
			}

			asked = time.Time{}
			continue
		}

		if t.Reused {
			next.Reused = true
		}

		t = next
		if outage > 0 {
			outage = 0
			announced = r.resume(t)
		}
	}
}

// once the job exists, network errors only delay the answer
func (r *runner) reconnect(ctx context.Context, err error, outage int) (int, error) {
	if ctx.Err() != nil {
		return outage, err
	}

	if !api.Transient(err) {
		return outage, err
	}

	if outage == 0 {
		r.send(Reconnecting)
	}

	if err := r.c.Sleep(ctx, getBackoff(outage)); err != nil {
		return outage, err
	}

	return outage + 1, nil
}

func getBackoff(outage int) time.Duration {
	return min(firstBackoff<<min(outage, 4), maxBackoff)
}

func (r *runner) resume(t *api.Transcription) bool {
	if isWorking(t) {
		r.send(Transcribing)
		return true
	}

	if !t.Terminal() {
		r.send(Queued)
	}

	return false
}

// some servers answer wait=60 at once, avoid a hot loop
func (r *runner) pace(ctx context.Context, asked time.Time) error {
	if asked.IsZero() {
		return nil
	}

	pause := minPollGap - time.Since(asked)
	if pause <= 0 {
		return nil
	}

	return r.c.Sleep(ctx, pause)
}

func isWorking(t *api.Transcription) bool {
	return slices.Contains([]string{api.StatusFetching, api.StatusTranscribing}, t.Status)
}

func buildJobError(t *api.Transcription) error {
	apiErr := &api.Error{
		Code:    t.Status,
		Message: "The transcription was " + t.Status,
	}
	if t.Error != nil {
		apiErr.Code = t.Error.Code
		apiErr.Message = t.Error.Message
	}

	return apiErr
}

func (r *runner) query() api.TranslationQuery {
	if r.plain {
		return api.TranslationQuery{}
	}

	return api.TranslationQuery{Mode: r.opt.TranslationMode, Language: r.opt.Translate}
}

// done once the transcript is terminal and the asked translation has ended
func (r *runner) isSettled(t *api.Transcription) bool {
	if !t.Terminal() {
		return false
	}

	if r.plain || r.opt.Translate == "" || t.Status != api.StatusCompleted {
		return true
	}

	tr := t.Translation
	if tr == nil || tr.Language != r.opt.Translate {
		return false
	}

	return tr.Status == api.TranslationCompleted || tr.Status == api.TranslationFailed
}

// 30 reads, each paced by minPollGap (2s), so about a minute before giving up
const maxMissingReads = 30

// the worker adds the translation row a moment after the transcript completes
func (r *runner) isPending(err error, missing *int) bool {
	if !api.IsCode(err, api.CodeTranslationNotFound) {
		return false
	}

	*missing++

	return *missing <= maxMissingReads
}
