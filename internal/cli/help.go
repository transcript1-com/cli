package cli

const helpText = `transcript1 transcribes public videos from YouTube, X, TikTok, Instagram,
Facebook, Bluesky, Twitch, Dailymotion, Pinterest, LinkedIn and Snapchat
or local audio and video files.

Usage:
  transcript1 [flags] <input>...   transcribe links, files or folders
  transcript1 get [flags] <id>     fetch an earlier transcription and wait if it is still running
  transcript1 login                sign in through the browser
  transcript1 logout               sign out and revoke the CLI key
  transcript1 update               install the latest release
  transcript1 --version | --help

Pass a supported public video link, an audio or video file, or a folder of media files.
New sources: completed Twitch VODs/clips, Dailymotion videos, native Pinterest
video pins (first native block), LinkedIn public video posts and Snapchat Spotlight.
No private/login-required media, live streams or collections. New hosts require HTTPS.
URL time parameters do not trim media. Native captions are conditional on a usable track.
Dailymotion supports direct SRT, Bluesky requires a supported trusted PDS, and LinkedIn
supports public native posts (not Learning). Caption kind is null when authorship is unknown.
Use - to read one input per line from stdin.
By default, one input prints to stdout. Several inputs save one file each in
./transcripts.

Flags:
  -f, --format text|srt|vtt|json   output format (default text)
  -o, --out <path>                 output file or folder
      --speakers                   add speaker labels
      --timestamps                 put [hh:mm:ss] before each line (text only)
      --language <code>            ISO 639-1 code or auto (default auto)
      --source auto|captions|stt   transcript source (default auto)
                                   captions: YouTube, X, TikTok, Bluesky, Dailymotion and LinkedIn
      --translate <code>           also translate to a two-letter language (de, es, ...)
      --translation both|only      with --translate: original and translation, or the
                                   translation alone (default both)
      --jobs <n>                   inputs running at once, 1-20 (default 2)
      --fresh                      do not reuse a link transcription from
                                   the last 24 hours
      --overwrite                  redo YouTube links and local files whose
                                   output file already exists
      --no-wait                    start, print the id and status, and exit
      --json                       one JSON line per input on stdout
  -q, --quiet                      no progress or summary, only errors

With --translate, files are named <name>.<orig>-<code>.<ext> (both) or <name>.<code>.<ext> (only).
get accepts -f, -o, --timestamps, --translate, --translation, --no-wait, --json and -q.
login accepts --with-key (paste an API key) and --no-browser (only print the link).

Examples:
  transcript1 'https://youtu.be/dQw4w9WgXcQ'
  transcript1 -f srt -o interview.srt interview.mp3
  transcript1 -o transcripts/ ./recordings

File patterns like recordings/*.mp3 work, also on Windows.
Tip: in zsh, quote links. An unquoted & splits the command, and ? is a glob unless you use the alias the installer adds.
t1 is a short alias for transcript1.
Sign in first with transcript1 login, or set TRANSCRIPT1_API_KEY.
`
