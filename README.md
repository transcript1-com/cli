# transcript1

transcript1 transcribes supported public video links or local audio and video
files from your terminal.
Read the [CLI docs](https://transcript1.com/docs/cli) for setup, batch inputs and output options.

## Install

macOS and Linux:

```sh
curl -fsSL https://transcript1.com/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://transcript1.com/install.ps1 | iex
```

On macOS, the binary is not notarized. If you download an archive in a browser, remove the quarantine flag before
running it:

```sh
xattr -d com.apple.quarantine transcript1
```

## Sign in

```sh
transcript1 login
```

`transcript1 login` opens transcript1.com, or prints the link over SSH or without a display. Compare the terminal's code
with the page and click Approve. The CLI waits for approval and saves a key named `transcript1 CLI (<computer name>)`.
It appears on the [API keys page](https://transcript1.com/dashboard/account/tokens). Use `--no-browser` to print the link without
opening a browser. To paste a key, run `transcript1 login --with-key`. Piped input still works: `transcript1 login < key.txt`.

For CI and agents, set `TRANSCRIPT1_API_KEY`; it takes priority over the saved key. An agent without a terminal or a key
can run `transcript1 login < /dev/null` and send you the link to approve. `transcript1 logout` revokes the CLI key and
removes it from your computer. If revocation fails, it removes the saved key and asks you to revoke it on the API keys
page. Pasted keys must be revoked on that page.

## Use

```sh
transcript1 'https://youtu.be/dQw4w9WgXcQ'
transcript1 'https://x.com/jack/status/20'
transcript1 -f srt -o interview.srt interview.mp3
transcript1 -o transcripts/ ./recordings
```

Use a YouTube, X, TikTok, Instagram, Facebook, Bluesky, Twitch, Dailymotion, Pinterest, LinkedIn or Snapchat link.
The new sources support completed Twitch VODs/clips, Dailymotion videos, native Pinterest video pins (first native block),
LinkedIn public video posts and Snapchat Spotlight. Public recorded individual media only: no private/login-required
media, supplied account cookies, live streams or collections. New hosts require HTTPS without credentials or custom ports.
YouTube, X, TikTok, Bluesky, Dailymotion and LinkedIn use native captions when a usable track exists with `--source auto`,
otherwise speech-to-text. `--source captions` is supported on these six platforms and never falls back to speech-to-text.
Twitch, Pinterest, Snapchat, Instagram and Facebook use `auto` or `stt`; Facebook caption retrieval remains unproven and is not enabled.
Dailymotion supports direct SRT, not caption playlists; Bluesky captions require a supported trusted PDS, not arbitrary
federated hosts; LinkedIn supports public native posts, not Learning.
Results preserve `youtube_captions`, `x_captions`, `tiktok_captions`, `bluesky_captions`, `dailymotion_captions`,
`linkedin_captions` or `speech_to_text` provenance in JSON. Native `caption_kind` may be null when authorship is unknown,
not implicitly manual. X and the four new caption paths have segment timing only (`words: null`), without speaker labels.
`--source stt` and `--speakers` bypass captions; `--source captions` cannot be combined with `--speakers` or uploads.
URL time parameters do not trim media. Keep returned media IDs opaque, including Twitch clip and Spotlight IDs.
See [Sources and options](https://transcript1.com/docs/sources-and-options) for exact accepted hosts, paths and short links.
For existing X, TikTok, Instagram, Facebook and Bluesky posts with several videos, only the first video is transcribed.

By default, one input prints to stdout. Several inputs save one file each in `./transcripts`. Run `transcript1 --help`
(or `transcript1` alone) for every flag. `t1` is a short alias for `transcript1`.

File patterns like `recordings/*.mp3` work, also on Windows.

Tip: in zsh, quote links. An unquoted `&` splits the command, and `?` is a glob unless you use the alias the installer adds.

Use `--json` to print one JSON line per input to stdout, with no progress or summary:

```sh
transcript1 --json 'https://youtu.be/dQw4w9WgXcQ'
```

Run `transcript1 get <id>` to fetch an earlier transcription.

Translate with `--translate <code>` (two letters, e.g. `de`); translation is free. `--translation both|only` (default `both`)
keeps the original with the translation under each line, or outputs the translation alone. Files are named
`<name>.<orig>-<code>.<ext>` for `both` and `<name>.<code>.<ext>` for `only`, for example `talk.en-de.srt`. Works with
`transcript1 get --translate de <id>` too, which requests the translation and waits for it. A failed translation fails
that input (exit 1) with `translation failed: ...`.

```sh
transcript1 --translate de -f srt -o talk.en-de.srt talk.mp3
transcript1 get --translate es --translation only tr_123
```

## Update

```sh
transcript1 update
```

Versions 1.1.0 and older accept YouTube links only. Update to use the other platforms.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | every input succeeded or was skipped (YouTube links and local files with existing output) |
| 1 | at least one input failed or was skipped for lack of credits |
| 2 | usage or sign-in problem |
| 130 | interrupted |

## Build from source

```sh
go build ./cmd/transcript1
```

## Releasing

Set up releases once:

1. Cloudflare: create the R2 bucket `transcript1-downloads` with the custom domain `downloads.transcript1.com`. Have R2
   credentials, or `wrangler login`, in the shell that runs releases.
2. `go run ./cmd/release-tool keygen <path outside the repo>`. Commit `internal/update/release-key.pub`, back up the
   private key, and keep its path in `TRANSCRIPT1_RELEASE_KEY_FILE`.
3. Optional: create the GitHub repo `transcript1-com/cli` and run `gh auth login` for the mirror.
4. Run `scripts/release.sh <version>`, then deploy the site.

`scripts/release.sh <version>` (strictly `x.y.z`) checks the working tree, runs vet and tests, builds the five targets,
packages them, signs `latest.json`, uploads to R2 and verifies the public URLs. release.sh tags locally; push master and
`v<version>` (`git push origin master v<version>`), then run `scripts/mirror-release-github.sh <version>`, which creates
the GitHub release from the pushed tag when `gh` is installed. release.sh also tries the mirror at the end; until the
tag is pushed, that attempt fails with a warning and the same retry command. The R2 release stays published. A dry run
never calls `gh`.

If a release stops after uploading the archives but before uploading `latest.json`, a re-run refuses to overwrite the
archives. Run
`R2_RELEASE_RESUME=1 scripts/release.sh <version>` to check the uploaded files against the local ones and publish
`latest.json`. It reuses the archives in `dist/<version>` and does not rebuild.

| Variable | Meaning |
|---|---|
| `TRANSCRIPT1_RELEASE_KEY_FILE` | path of the private release key (required) |
| `TRANSCRIPT1_RELEASE_PUB_FILE` | dry runs only: public key to check against instead of `internal/update/release-key.pub` |
| `R2_RELEASE_UPLOADER` | `aws` (default) or `wrangler` |
| `R2_RELEASE_BUCKET` | default `transcript1-downloads` |
| `R2_RELEASE_BASE_URL` | default `https://downloads.transcript1.com` |
| `R2_RELEASE_ENDPOINT` | R2 S3 endpoint, required for `aws` |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | R2 credentials for `aws` |
| `R2_RELEASE_DRY_RUN=1` | build, package and sign, print the uploads, skip R2 and the tag |
| `R2_RELEASE_RESUME=1` | skip the versioned uploads, verify them, publish `latest.json` |
| `GITHUB_MIRROR_REPO` | default `transcript1-com/cli`, used by the mirror script |

## License

MIT
