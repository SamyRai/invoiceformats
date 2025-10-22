package zugferd

import (
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"invoiceformats/pkg/models"
	xmlpkg "invoiceformats/pkg/xml"
)

// TestZUGFeRD_XML_Valid generates ZUGFeRD XML from a minimal invoice and validates it against the project's CII XSD.
func TestZUGFeRD_XML_Valid(t *testing.T) {
	now := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)

	invoice := models.InvoiceDetails{
		ID:       uuid.New(),
		Number:   "INV-TEST-001",
		Date:     now,
		DueDate:  now.AddDate(0, 0, 30),
		Currency: models.Currency{Code: "EUR", Symbol: "€", Rate: decimal.NewFromInt(1)},
		Lines: []models.InvoiceLine{
			{
				ID:          uuid.New(),
				Description: "Test item",
				Quantity:    decimal.NewFromInt(1),
				UnitPrice:   decimal.NewFromFloat(100.0),
				TaxRate:     decimal.Zero,
			},
		},
	}
	invoice.CalculateTotals()

	data := models.InvoiceData{
		Provider: models.CompanyInfo{
			ID:      uuid.New(),
			Name:    "Seller Co",
			Address: models.Address{Street: "Main 1", City: "Berlin", PostalCode: "10115", Country: "DE"},
			Email:   "seller@example.com",
			VATID:   "DE123456789",
		},
		Client: models.ClientInfo{
			ID:      uuid.New(),
			Name:    "Buyer Co",
			Address: models.Address{Street: "Client 1", City: "Munich", PostalCode: "80331", Country: "DE"},
			Email:   "buyer@example.com",
			VATID:   "DE987654321",
		},
		Invoice: invoice,
	}

	builder := ZUGFeRDBasicXMLBuilder{}
	xmlBytes, err := builder.BuildXML(data)
	if err != nil {
		t.Fatalf("BuildXML failed: %v", err)
	}

	// Use the CII XSD path used by the service
	xsdPath := "external/xrechnung_schema/resources/cii/16b/xsd/CrossIndustryInvoice_100pD16B.xsd"
	// If the XSD is not present in the workspace, skip this test to avoid failures on dev machines
	if _, err := os.Stat(xsdPath); err != nil {
		t.Skipf("XSD not available (%s), skipping schema validation test: %v", xsdPath, err)
	}
	if err := xmlpkg.ValidateXMLWithSchema(xmlBytes, xsdPath); err != nil {
		t.Fatalf("XML failed XSD validation: %v", err)
	}
}
