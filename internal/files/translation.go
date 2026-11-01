package files

import "strings"

// Translation describes the translated variant of an output file.
type Translation struct {
	Lang string
	// Only is true when the file holds the translation alone.
	Only bool
	// Orig is the transcript language, empty while it is still unknown.
	Orig string
}

func (t Translation) tag() string {
	if t.Lang == "" {
		return ""
	}

	if t.Only {
		return t.Lang
	}

	orig := "orig"
	if t.Orig != "" {
		orig = Sanitize(strings.ToLower(t.Orig))
	}

	return orig + "-" + t.Lang
}

func (t Translation) suffix() string {
	tag := t.tag()
	if tag == "" {
		return ""
	}

	return "." + tag
}

// an unknown original language matches any <orig>-<lang> tag
func (t Translation) matches(tag string) bool {
	if t.Orig == "" && !t.Only {
		return strings.HasSuffix(tag, "-"+t.Lang) && len(tag) > len(t.Lang)+1
	}

	return tag == t.tag()
}
