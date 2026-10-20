package inputs

import (
	"net/url"
	"slices"
	"strings"
)

const PlatformYouTube = "youtube"

// same host lists as the api; paths are left to the api
var socialHosts = map[string]string{
	"x.com":                 "x",
	"www.x.com":             "x",
	"mobile.x.com":          "x",
	"twitter.com":           "x",
	"www.twitter.com":       "x",
	"mobile.twitter.com":    "x",
	"tiktok.com":            "tiktok",
	"www.tiktok.com":        "tiktok",
	"m.tiktok.com":          "tiktok",
	"vm.tiktok.com":         "tiktok",
	"vt.tiktok.com":         "tiktok",
	"instagram.com":         "instagram",
	"www.instagram.com":     "instagram",
	"m.instagram.com":       "instagram",
	"facebook.com":          "facebook",
	"www.facebook.com":      "facebook",
	"m.facebook.com":        "facebook",
	"web.facebook.com":      "facebook",
	"mbasic.facebook.com":   "facebook",
	"fb.watch":              "facebook",
	"bsky.app":              "bluesky",
	"twitch.tv":             "twitch",
	"www.twitch.tv":         "twitch",
	"m.twitch.tv":           "twitch",
	"go.twitch.tv":          "twitch",
	"clips.twitch.tv":       "twitch",
	"dailymotion.com":       "dailymotion",
	"www.dailymotion.com":   "dailymotion",
	"touch.dailymotion.com": "dailymotion",
	"dai.ly":                "dailymotion",
	"pinterest.com":         "pinterest",
	"www.pinterest.com":     "pinterest",
	"linkedin.com":          "linkedin",
	"www.linkedin.com":      "linkedin",
	"snapchat.com":          "snapchat",
	"www.snapchat.com":      "snapchat",
}

func DetectPlatform(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", false
	}

	if !slices.Contains([]string{"http", "https"}, u.Scheme) {
		return "", false
	}

	host := strings.ToLower(u.Hostname())
	if _, ok := readYouTubeHost(host); ok {
		return PlatformYouTube, true
	}

	platform, ok := socialHosts[host]
	if slices.Contains([]string{"twitch", "dailymotion", "pinterest", "linkedin", "snapchat"}, platform) &&
		(u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443")) {
		return "", false
	}

	return platform, ok
}
