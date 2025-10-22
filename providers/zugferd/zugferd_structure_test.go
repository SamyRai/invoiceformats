package zugferd

import (
	"strings"
	"testing"

	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"invoiceformats/pkg/models"
)

// TestZUGFeRD_Structure ensures generated XML uses the expected element names and avoids known-bad elements.
func TestZUGFeRD_Structure(t *testing.T) {
	now := time.Now()
	invoice := models.InvoiceDetails{
		ID:       uuid.New(),
		Number:   "INV-STRUCT-001",
		Date:     now,
		Currency: models.Currency{Code: "EUR", Symbol: "€", Rate: decimal.NewFromInt(1)},
		Lines: []models.InvoiceLine{
			{ID: uuid.New(), Description: "Item", Quantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromFloat(10.0), TaxRate: decimal.Zero},
		},
	}
	invoice.CalculateTotals()

	data := models.InvoiceData{
		Provider: models.CompanyInfo{ID: uuid.New(), Name: "P", Address: models.Address{Street: "S", City: "C", Country: "DE"}, Email: "p@x.com"},
		Client:   models.ClientInfo{ID: uuid.New(), Name: "C", Address: models.Address{Street: "S2", City: "C2", Country: "DE"}, Email: "c@x.com"},
		Invoice:  invoice,
	}

	b := ZUGFeRDBasicXMLBuilder{}
	xmlBytes, err := b.BuildXML(data)
	if err != nil {
		t.Fatalf("BuildXML failed: %v", err)
	}
	s := string(xmlBytes)

	// Required elements
	if !strings.Contains(s, "rsm:SupplyChainTradeTransaction") {
		t.Errorf("expected SupplyChainTradeTransaction element in XML")
	}
	if !strings.Contains(s, "ram:ApplicableHeaderTradeAgreement") {
		t.Errorf("expected ApplicableHeaderTradeAgreement under transaction")
	}
	if !strings.Contains(s, "ram:IncludedSupplyChainTradeLineItem") {
		t.Errorf("expected IncludedSupplyChainTradeLineItem for line items")
	}

	// Forbidden elements (XSD previously rejected these in validation)
	if strings.Contains(s, "ram:SpecifiedTradeProduct") {
		t.Errorf("generated XML contains ram:SpecifiedTradeProduct which XSD rejects; use ram:DescriptionCode or ram:AssociatedDocumentLineDocument instead")
	}
}
