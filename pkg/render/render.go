package render

import (
	"embed"
	"fmt"
	"invoiceformats/pkg/models"
	"invoiceformats/pkg/render/functions"
	"invoiceformats/pkg/render/interfaces"
	"invoiceformats/pkg/render/locale"
	"invoiceformats/pkg/render/template"
)

//go:embed templates/* locales/*
var templateFS embed.FS

// NewRenderer creates a TemplateRenderer with embedded templates and injected i18n provider.
func NewRenderer(i18nProvider interfaces.TranslatorProvider) interfaces.TemplateRenderer {
	return &template.Renderer{
		TemplateFS:    templateFS,
		TemplateFuncs: functions.NewTemplateFuncs(i18nProvider("en", nil)), // default, will be replaced per call
		I18nProvider:  i18nProvider,
	}
}

// NewLocaleLoader creates a LocaleLoader with embedded locale data.
//
// It prefers an embedded filesystem (the package-level `templateFS`) which
// contains per-language files under `locales/<lang>.json`. When called with
// `embeddedData` the returned loader will also include that byte slice as a
// single-language fallback. Prefer using this helper instead of constructing
// `locale.Loader` directly so the EmbeddedFS is wired correctly.
func NewLocaleLoader(embeddedData []byte) interfaces.LocaleLoader {
	// prefer embedded FS-based loader which can read per-language files
	return &locale.Loader{EmbeddedData: embeddedData, EmbeddedFS: templateFS}
}

// NewLocaleLoaderFromEmbedded returns a LocaleLoader that reads per-language
// locale files directly from the embedded filesystem. Use this when you don't
// need a single-language EmbeddedData byte slice and want to make the intent
// explicit in callers/tests.
func NewLocaleLoaderFromEmbedded() interfaces.LocaleLoader {
	return &locale.Loader{EmbeddedFS: templateFS}
}

// TranslatorFromMap returns a simple translator function that looks up keys
// from the provided locale map and falls back to the key itself when missing.
func TranslatorFromMap(loc map[string]string) func(string) string {
	return func(key string) string {
		if v, ok := loc[key]; ok {
			return v
		}
		return key
	}
}

// TranslatorProviderFromMap returns an interfaces.TranslatorProvider that
// ignores the requested language and returns a translator bound to the given
// locale map. This is small helper to reduce repeated closure boilerplate in
// callers/tests that already have the locale map prepared.
func TranslatorProviderFromMap(loc map[string]string) interfaces.TranslatorProvider {
	return func(lang string, _ map[string]string) func(string) string {
		return TranslatorFromMap(loc)
	}
}

// ReadEmbeddedLocaleBytes returns the raw JSON bytes for a given embedded
// locale file (e.g. "en" => "locales/en.json"). This removes reliance on
// relative filesystem paths in tests and callers.
func ReadEmbeddedLocaleBytes(lang string) ([]byte, error) {
	p := fmt.Sprintf("locales/%s.json", lang)
	return templateFS.ReadFile(p)
}

// The following functions are for backward compatibility and simple use cases.
// For advanced use, use the interfaces directly.

// RenderHTML renders invoice data to HTML using embedded templates.
func RenderHTML(data models.InvoiceData, templatePath string, i18nProvider interfaces.TranslatorProvider) (string, error) {
	renderer := NewRenderer(i18nProvider)
	return renderer.Render(data, templatePath)
}

// RenderHTMLWithLocale renders invoice data to HTML with custom locale and template paths.
func RenderHTMLWithLocale(data models.InvoiceData, templatePath, localePath string, i18nProvider interfaces.TranslatorProvider, localeLoader interfaces.LocaleLoader) (string, error) {
	lang := data.Invoice.Language
	if lang == "" {
		lang = "en"
	}
	locales, err := localeLoader.Load(lang, localePath)
	if err != nil {
		return "", err
	}
	tFunc := func(key string) string {
		if v, ok := locales[key]; ok {
			return v
		}
		return key
	}
	renderer := &template.Renderer{
		TemplateFS:    templateFS,
		TemplateFuncs: functions.NewTemplateFuncs(tFunc),
		I18nProvider:  i18nProvider,
	}
	return renderer.Render(data, templatePath)
}

// RenderOutputName renders the output_name block or returns a default name.
func RenderOutputName(data models.InvoiceData, templatePath string, i18nProvider interfaces.TranslatorProvider) (string, error) {
	renderer := NewRenderer(i18nProvider)
	return renderer.RenderOutputName(data, templatePath)
}

// TODO [context: render.go, priority: medium, effort: 2h]: Refactor i18n package to support dependency injection for locale sources (embedded, file, remote)
// TODO [context: render.go, priority: low, effort: 1h]: Add support for multiple template types and dynamic selection
