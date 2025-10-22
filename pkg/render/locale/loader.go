package locale

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
)

// Loader implements LocaleLoader for file-based and embedded sources.
type Loader struct {
	EmbeddedData []byte // If set, use this as the embedded locale data
	EmbeddedFS   fs.FS  // optional embedded filesystem to read per-language files
}

// Load loads locales from embedded data or a custom file path.
func (l *Loader) Load(lang, customPath string) (map[string]string, error) {
	var locales map[string]map[string]string
	var single map[string]string
	var data []byte
	var err error

	// If a custom path is provided, read it first (file or directory)
	if customPath != "" {
		// If customPath is a directory, try to read <customPath>/<lang>.json
		info, statErr := os.Stat(customPath)
		if statErr == nil && info.IsDir() {
			p := fmt.Sprintf("%s/%s.json", customPath, lang)
			data, err = os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(data, &single); err != nil {
				return nil, err
			}
			return single, nil
		}
		// Otherwise attempt to read the file directly
		data, err = os.ReadFile(customPath)
		if err != nil {
			return nil, err
		}
	} else if l.EmbeddedFS != nil {
		// Try per-language file from embedded FS: locales/<lang>.json
		p := fmt.Sprintf("locales/%s.json", lang)
		data, err = fs.ReadFile(l.EmbeddedFS, p)
		if err == nil {
			if err := json.Unmarshal(data, &single); err != nil {
				return nil, err
			}
			return single, nil
		}
		// If per-language file is not present, return an error (no combined fallback)
		return nil, fmt.Errorf("locale %s not found in embedded locales", lang)
	} else if l.EmbeddedData != nil {
		data = l.EmbeddedData
	} else {
		return nil, fmt.Errorf("no locale data provided")
	}

	// Try combined format first (map[string]map[string]string)
	if err := json.Unmarshal(data, &locales); err == nil {
		if lmap, ok := locales[lang]; ok {
			return lmap, nil
		}
		return nil, fmt.Errorf("locale %s not found", lang)
	}

	// Try single-language map[string]string
	if err := json.Unmarshal(data, &single); err == nil {
		// If this loader was constructed with EmbeddedData (single-language),
		// only return it for the default 'en' language to avoid silently
		// returning English when another language was requested.
		if l.EmbeddedData != nil && l.EmbeddedFS == nil {
			if lang != "en" {
				return nil, fmt.Errorf("locale %s not found in embedded single-language data", lang)
			}
		}
		return single, nil
	}

	return nil, fmt.Errorf("failed to parse embedded locale data for %s", lang)
}
