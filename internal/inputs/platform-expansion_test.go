package inputs

import "testing"

func TestQualifiedPlatformHosts(t *testing.T) {
	cases := []struct {
		platform string
		hosts    []string
	}{
		{"twitch", []string{"twitch.tv", "www.twitch.tv", "m.twitch.tv", "go.twitch.tv", "clips.twitch.tv"}},
		{"dailymotion", []string{"dailymotion.com", "www.dailymotion.com", "touch.dailymotion.com", "dai.ly"}},
		{"pinterest", []string{"pinterest.com", "www.pinterest.com"}},
		{"linkedin", []string{"linkedin.com", "www.linkedin.com"}},
		{"snapchat", []string{"snapchat.com", "www.snapchat.com"}},
	}
	for _, c := range cases {
		for _, host := range c.hosts {
			t.Run(host, func(t *testing.T) {
				u := "https://" + host + "/single-media?t=30"
				assertSocialLink(t, u, c.platform)
				for _, unsafe := range []string{"http://" + host, "https://user@" + host, "https://@" + host, "https://" + host + ":8443", "https://" + host + ".evil.example"} {
					if got, ok := DetectPlatform(unsafe + "/single-media"); ok {
						t.Fatalf("accepted unsafe URL %s as %s", unsafe, got)
					}
				}
			})
		}
	}
}

func TestUnqualifiedHostsRemainUnsupported(t *testing.T) {
	for _, host := range []string{"reddit.com", "vimeo.com", "threads.com", "pin.it", "lnkd.in", "pinterest.co.uk"} {
		if platform, ok := DetectPlatform("https://" + host + "/123"); ok {
			t.Fatalf("accepted %s as %s", host, platform)
		}
	}
}
