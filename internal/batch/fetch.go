package batch

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/transcript1-com/cli/internal/api"
	"github.com/transcript1-com/cli/internal/files"
	"github.com/transcript1-com/cli/internal/inputs"
)

func Fetch(ctx context.Context, c *api.Client, id string, opt Options, emit func(Event)) Result {
	wait := waitSeconds
	if opt.NoWait {
		wait = 0
	}

	t, err := c.Get(ctx, id, wait)
	if err != nil {
		in := inputs.Input{Raw: id}
		return newRunner(c, 0, in, opt, false, emit).emitFinished(markFailed(Result{Input: in}, err))
	}

	r := newRunner(c, 0, buildInput(t), opt, false, emit)
	r.id = t.ID
	r.plain = opt.Translate != ""

	return r.emitFinished(r.handleFetched(ctx, t))
}

func (r *runner) handleFetched(ctx context.Context, t *api.Transcription) Result {
	res := Result{
		Index: r.idx,
		Input: r.in,
		T:     t,
	}
	if r.opt.NoWait {
		res.Status = Started
		return res
	}

	if path, ok := r.findExisting(t); ok {
		res.Status = Skipped
		res.File = path

		return res
	}

	if r.opt.Translate != "" {
		return r.completeTranslated(ctx, res)
	}

	return r.complete(ctx, res)
}

func isLinkSource(src api.Source) bool {
	if src.Platform == "" {
		return false
	}

	return src.Platform != "upload"
}

func buildInput(t *api.Transcription) inputs.Input {
	if isLinkSource(t.Source) {
		in := inputs.Input{
			Raw:      t.Source.URL,
			Kind:     inputs.Link,
			Platform: t.Source.Platform,
			URL:      t.Source.URL,
			VideoID:  t.Source.MediaID,
		}
		if in.VideoID == "" {
			in.VideoID = t.ID
		}

		// a live session has no url, name the line after the transcription
		if in.Raw == "" {
			in.Raw = t.ID
		}

		return in
	}

	in := inputs.Input{
		Raw:  t.Source.Filename,
		Kind: inputs.File,
		Name: buildServerName(t.Source.Filename),
		Size: t.Source.Size,
	}

	return in
}

// the server echoes the name, it must not escape the folder
func buildServerName(filename string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	stem := files.Sanitize(strings.TrimSuffix(base, ext))
	if ext != "."+files.Sanitize(strings.TrimPrefix(ext, ".")) {
		ext = ""
	}

	return stem + ext
}

// a translation can only be requested once the transcript is done
func (r *runner) completeTranslated(ctx context.Context, res Result) Result {
	t, err := r.wait(ctx, res.T)
	res.T = t
	if err != nil {
		return r.fail(ctx, res, err)
	}

	if t.Status != api.StatusCompleted {
		return markFailed(res, buildJobError(t))
	}

	if _, err := r.c.Translate(ctx, t.ID, r.opt.Translate); err != nil {
		return markFailed(res, err)
	}

	r.plain = false
	next, err := r.c.GetTranslated(ctx, t.ID, 0, r.query())
	if err != nil {
		return markFailed(res, r.wrapTranslationErr(err, t.ID))
	}

	next.Reused = t.Reused
	res.T = next

	return r.complete(ctx, res)
}
