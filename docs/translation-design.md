# CLI translation support — bounded design (2026-11-01)

User asked "Support cli too" and then left (autonomous). Approved by controller under that delegation.

## Behavior
- `--translate <lang>` (two lowercase letters; anything else → exit 2 with a usage error)
  - On transcribe: sends `translate_to` on link creates and on uploads (CreateOptions.TranslateTo).
  - On `get <id>`: calls `POST /v1/transcriptions/{id}/translations {language}` (idempotent; a failed translation is retried), then waits and outputs.
- `--translation both|only`: valid only together with `--translate`, otherwise exit 2. Defaults to `both` when `--translate` is set.
- Waiting:
  - When `--translate` is set, every wait/get poll sends `translation=<mode>&translation_language=<lang>`. The API holds `wait` until that translation is terminal.
  - The CLI treats the job as done only when the transcript is completed AND the selected translation (from the response's `translation` object) is `completed` or `failed`.
  - A missing translation row is not done (API placeholder `processing`).
- Rendering:
  - text/srt/vtt: `GET /v1/transcriptions/{id}?format=…&translation=<mode>&translation_language=<lang>` (+ `timestamps`).
  - json: raw transcription JSON fetched with the same translation params.
- File names when `--translate` is set:
  - `only`: base name + `.<lang>.<ext>`
  - `both`: base name + `.<orig>-<lang>.<ext>`
  - `<orig>` is the transcription's `language`, lowercased, falling back to `orig`.
  - Without `--translate`, names are unchanged.
  - The existing-output skip logic must use the same names.
- Errors:
  - A translation `failed`: that input fails with exit 1 and the message "translation failed: <code/message>". In a batch, the other inputs continue.
  - 404 `translation_not_found`: "no <lang> translation for <id>".
  - 409 `transcript_not_ready` on `get --translate` for an unfinished job: wait for completion first, then request.
- Fake API (`internal/fakeapi`) gains:
  - `translate_to` on creates;
  - POST translations;
  - a `translations` list and the `translation` object;
  - `translation`/`translation_language` on get and render;
  - bilingual srt/vtt (original line, then translated line);
  - a deterministic translated text, e.g. `[de] <text>`;
  - a configurable delay or failure for tests.
- Help text, README and `--help` document both flags.

## Out of scope
- Several languages in one run.
- A `list` or `delete` command.
- A release, tag or push (the user is away, and the repo has 3 unpushed commits of theirs).

## Testing
`go test ./...` and `go vet ./...` must pass, with tests for:
- flag validation;
- create bodies;
- `get --translate` calling POST and waiting;
- file names for both modes;
- render query params;
- translation failed → exit 1, others continue;
- `translation_not_found` message.

## Notes (round 1)
- The skip-existing check before a create cannot know the original language yet, so it matches any `<orig>-<lang>` file for `both` mode. After a fetch (`get`) the language is known and the name is exact.
- `-o <file>` is used verbatim: no translation suffix is added to an explicit file name.
- A `translation_not_found` during waits is retried up to 30 reads, paced by `minPollGap` (2s), then reported as "no <lang> translation for <id>".
