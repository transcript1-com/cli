package inputs

import (
	"fmt"
	"strings"
)

const errUnsupportedTemplate = "%s: Use a supported public video link or a local audio/video file; see transcript1 --help"

func newLink(raw string) (Input, error) {
	link := strings.TrimSpace(raw)
	platform, ok := DetectPlatform(link)
	if !ok {
		return Input{}, fmt.Errorf(errUnsupportedTemplate, raw)
	}

	in := Input{
		Raw:      raw,
		Kind:     Link,
		Platform: platform,
		URL:      link,
	}
	if platform != PlatformYouTube {
		return in, nil
	}

	id, canonical, ok := ParseYouTube(link)
	if !ok {
		return Input{}, fmt.Errorf(errUnsupportedTemplate, raw)
	}

	in.URL = canonical
	in.VideoID = id

	return in, nil
}
