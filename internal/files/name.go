package files

import (
	"path/filepath"
	"strings"

	"github.com/transcript1-com/cli/internal/inputs"
)

func Name(in inputs.Input, title, format string, fullName bool) string {
	return NameTranslated(in, title, format, fullName, Translation{})
}

func NameTranslated(in inputs.Input, title, format string, fullName bool, tr Translation) string {
	return baseName(in, title, fullName) + tr.suffix() + Ext(format)
}

func baseName(in inputs.Input, title string, fullName bool) string {
	if in.Kind == inputs.Link {
		return Sanitize(title) + " [" + Sanitize(in.VideoID) + "]"
	}

	if fullName {
		return in.Name
	}

	return strings.TrimSuffix(in.Name, filepath.Ext(in.Name))
}
