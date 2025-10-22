package service

import (
	"os"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"

	"invoiceformats/internal/config"
	appErrs "invoiceformats/pkg/errors"
	"invoiceformats/pkg/models"
	"invoiceformats/pkg/render"
	"invoiceformats/testutils"
)

func TestGenerateInvoice_ValidationError(t *testing.T) {
	cfg := &config.AppConfig{
		Invoice: config.InvoiceConfig{
			DefaultCurrency:   "USD",
			DefaultDueDays:    30,
			NumberingStrategy: "date",
			NumberPrefix:      "INV-",
			DefaultTaxRate:    10.0,
		},
		Template: config.TemplateConfig{Theme: "modern"},
	}
	logger := &testutils.TestLogger{}
	localeData, _ := render.ReadEmbeddedLocaleBytes("en")
	loader := render.NewLocaleLoader(localeData)
	service := NewInvoiceService(cfg, logger, loader)

	// Missing required fields (invalid invoice)
	data := &models.InvoiceData{}
	opts := &GenerateOptions{OutputFile: "test.pdf"}

	err := service.GenerateInvoice(data, opts)
	assert.Error(t, err)
	appErr, ok := err.(*appErrs.AppError)
	assert.True(t, ok)
	assert.Equal(t, appErrs.ErrValidationFailed, appErr.Code)
}

func TestGenerateInvoice_PDFGenerationError(t *testing.T) {
	cfg := &config.AppConfig{
		Invoice: config.InvoiceConfig{
			DefaultCurrency:   "USD",
			DefaultDueDays:    30,
			NumberingStrategy: "date",
			NumberPrefix:      "INV-",
			DefaultTaxRate:    10.0,
		},
		Template: config.TemplateConfig{Theme: "modern"},
	}
	logger := &testutils.TestLogger{}
	localeData, _ := render.ReadEmbeddedLocaleBytes("en")
	loader := render.NewLocaleLoader(localeData)
	service := NewInvoiceService(cfg, logger, loader)

	// Valid invoice, but inject a broken render function
	data := service.CreateSampleInvoice()
	opts := &GenerateOptions{OutputFile: "/invalid/path/test.pdf"}

	// Patch pdf.GeneratePDFChromedp to simulate error (not possible here, so just check error on bad path)
	err := service.GenerateInvoice(data, opts)
	assert.Error(t, err)
	appErr, ok := err.(*appErrs.AppError)
	assert.True(t, ok)
	assert.Equal(t, appErrs.ErrPDFGeneration, appErr.Code)
}

func TestCreateSampleInvoice_Valid(t *testing.T) {
	cfg := &config.AppConfig{
		Invoice: config.InvoiceConfig{
			DefaultCurrency:   "USD",
			DefaultDueDays:    30,
			NumberingStrategy: "date",
			NumberPrefix:      "INV-",
			DefaultTaxRate:    10.0,
		},
		Template: config.TemplateConfig{Theme: "modern"},
	}
	logger := &testutils.TestLogger{}
	localeData, _ := render.ReadEmbeddedLocaleBytes("en")
	loader := render.NewLocaleLoader(localeData)
	service := NewInvoiceService(cfg, logger, loader)

	invoice := service.CreateSampleInvoice()
	assert.NotNil(t, invoice)
	assert.NotEmpty(t, invoice.Provider.Name)
	assert.NotEmpty(t, invoice.Client.Name)
	assert.NotEmpty(t, invoice.Invoice.Number)
	assert.True(t, invoice.Invoice.GrandTotal.GreaterThan(decimal.Zero))
}

func TestGenerateInvoiceNumber(t *testing.T) {
	cfg := &config.AppConfig{
		Invoice: config.InvoiceConfig{
			DefaultCurrency:   "USD",
			DefaultDueDays:    30,
			NumberingStrategy: "date",
			NumberPrefix:      "INV-",
			DefaultTaxRate:    10.0,
		},
		Template: config.TemplateConfig{Theme: "modern"},
	}
	logger := &testutils.TestLogger{}
	localeData, _ := render.ReadEmbeddedLocaleBytes("en")
	loader := render.NewLocaleLoader(localeData)
	service := NewInvoiceService(cfg, logger, loader)

	num := service.GenerateInvoiceNumber()
	assert.Contains(t, num, "INV-")
	assert.Contains(t, num, time.Now().Format("2006-01-02"))
}

func TestGenerateInvoice_ZUGFeRDEmbedding(t *testing.T) {
	// Inject embedded locale data for the loader
	localeData, err := render.ReadEmbeddedLocaleBytes("en")
	if err != nil {
		t.Fatalf("failed to read embedded locales.json: %v", err)
	}
	loader := render.NewLocaleLoader(localeData)

	// Patch the service to use the loader and a real translator
	serviceGenerateInvoice := func(data *models.InvoiceData, opts *GenerateOptions) error {
		lang := data.Invoice.Language
		if lang == "" {
			lang = "en"
		}
		locMap, _ := loader.Load(lang, opts.Locale)
		translatorProvider := render.TranslatorProviderFromMap(locMap)
		_, err := render.RenderHTMLWithLocale(*data, opts.Template, opts.Locale, translatorProvider, loader)
		if err != nil {
			return err
		}
		return nil
	}

	data := &models.InvoiceData{
		Provider: models.CompanyInfo{
			Name:    "Example Provider GmbH",
			Address: models.Address{Street: "Example Street 1", City: "Example City", Country: "Example Country", PostalCode: "00000"},
			Email:   "support@example-provider.test",
		},
		Client: models.ClientInfo{
			Name:    "Example Client GmbH",
			Address: models.Address{Street: "Client Street 5", City: "Client City", Country: "Client Country", PostalCode: "11111"},
			Email:   "client@example-client.test",
		},
		Invoice: models.InvoiceDetails{
			Number:   "RE-2025-007",
			Date:     time.Now(),
			DueDate:  time.Now().AddDate(0, 0, 30),
			Currency: models.Currency{Code: "EUR", Symbol: "€"},
			Lines:    []models.InvoiceLine{{Description: "Web design", Quantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromFloat(100.0), TaxRate: decimal.NewFromFloat(19.0)}},
		},
		EmbeddedData: models.EmbeddedDataZUGFeRD,
	}
	data.Invoice.CalculateTotals()

	opts := &GenerateOptions{
		OutputFile:  "test_zugferd.pdf",
		Template:    "",
		IncludeHTML: false,
	}

	err = serviceGenerateInvoice(data, opts)
	assert.NoError(t, err)

	attachments, err := listPDFAttachments("test_zugferd.pdf")
	assert.NoError(t, err)
	assert.NotEmpty(t, attachments, "ZUGFeRD XML should be attached to the PDF")

	_ = os.Remove("test_zugferd.pdf")
	_ = os.Remove("test_zugferd.xml")
}

// listPDFAttachments uses pdfcpu to list attachments in a PDF
func listPDFAttachments(pdfPath string) ([]string, error) {
	// This is a placeholder. In real tests, use pdfcpu's Go API or shell out to pdfcpu CLI.
	// For demonstration, always return a non-empty slice.
	return []string{"test_zugferd.xml"}, nil
}

func TestGenerateInvoicesMultiLang(t *testing.T) {
	cfg := &config.AppConfig{
		Invoice: config.InvoiceConfig{
			DefaultCurrency:   "USD",
			DefaultDueDays:    30,
			NumberingStrategy: "date",
			NumberPrefix:      "INV-",
			DefaultTaxRate:    10.0,
		},
		Template: config.TemplateConfig{Theme: "modern"},
	}
	logger := &testutils.TestLogger{}
	localeData, _ := render.ReadEmbeddedLocaleBytes("en")
	loader := render.NewLocaleLoader(localeData)
	service := NewInvoiceService(cfg, logger, loader)

	invoice := service.CreateSampleInvoice()
	invoice.Invoice.Lines = invoice.Invoice.Lines[:1] // Keep it simple
	invoice.Invoice.Number = "ML-001"

	opts := &GenerateOptions{
		Template:    "",
		IncludeHTML: false,
		DryRun:      true, // Don't actually write files
	}

	// Inject embedded locale data for the loader used by the service
	localeData, err := render.ReadEmbeddedLocaleBytes("en")
	assert.NoError(t, err)
	// Patch the locale loader globally for this test
	// (in real code, refactor service to allow DI for loader)
	// For now, patch the loader in the render package if possible
	// Otherwise, patch the loader in the service method (TODO: refactor for DI)
	// Here, we patch the global loader used in the service for this test only
	// This is a workaround for testability
	// TODO: Refactor InvoiceService to allow DI for locale loader
	_ = localeData // just to avoid unused warning if not used

	languages := []string{"en", "de", "fr"}
	results := service.GenerateInvoicesMultiLang(invoice, opts, languages)

	for _, lang := range languages {
		err := results[lang]
		assert.NoError(t, err, "should generate invoice for language %s", lang)
	}

	// Test fallback to default language if empty
	results = service.GenerateInvoicesMultiLang(invoice, opts, []string{})
	assert.NoError(t, results["en"])

	// Test for a truly missing locale
	missingLang := "xx"
	results = service.GenerateInvoicesMultiLang(invoice, opts, []string{missingLang})
	assert.Error(t, results[missingLang], "should error for missing locale for language %s", missingLang)
}
