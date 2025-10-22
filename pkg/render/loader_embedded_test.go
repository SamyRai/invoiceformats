package render

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNewLocaleLoaderFromEmbedded verifies that the embedded FS-based
// locale loader can load per-language files included via go:embed. This
// guards against accidental removal of locale files or changes to the
// embed pattern.
func TestNewLocaleLoaderFromEmbedded(t *testing.T) {
	loader := NewLocaleLoaderFromEmbedded()
	languages := []string{"en", "de", "fr"}

	for _, lang := range languages {
		loc, err := loader.Load(lang, "")
		assert.NoError(t, err, "should load embedded locale %s", lang)
		// Expect a common key that all locale files should provide
		_, ok := loc["invoice"]
		assert.True(t, ok, "locale %s should contain key 'invoice'", lang)
	}
}
