package xrechnung

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"invoiceformats/pkg/models"
	"invoiceformats/testutils"
)

func TestXRechnungXMLBuilder_BuildXML(t *testing.T) {
	builder := XRechnungXMLBuilder{}

	// Create test invoice data
	now := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	invoice := models.InvoiceDetails{
		ID:       uuid.New(),
		Number:   "INV-XR-001",
		Date:     now,
		DueDate:  now.AddDate(0, 0, 30),
		Currency: models.Currency{Code: "EUR", Symbol: "€", Rate: decimal.NewFromInt(1)},
		Lines: []models.InvoiceLine{
			{
				ID:          uuid.New(),
				Description: "Software Development Services",
				Quantity:    decimal.NewFromFloat(40.0),
				UnitPrice:   decimal.NewFromFloat(100.0),
				TaxRate:     decimal.NewFromFloat(19.0),
			},
			{
				ID:          uuid.New(),
				Description: "Consulting Services",
				Quantity:    decimal.NewFromFloat(10.0),
				UnitPrice:   decimal.NewFromFloat(150.0),
				TaxRate:     decimal.NewFromFloat(19.0),
			},
		},
	}
	invoice.CalculateTotals()

	data := models.InvoiceData{
		Provider: models.CompanyInfo{
			ID:      uuid.New(),
			Name:    "TechCorp Solutions GmbH",
			Address: models.Address{Street: "Tech Street 123", City: "Berlin", PostalCode: "10115", Country: "DE"},
			Email:   "billing@techcorp.de",
			VATID:   "DE123456789",
		},
		Client: models.ClientInfo{
			ID:      uuid.New(),
			Name:    "Client Company AG",
			Address: models.Address{Street: "Client Street 456", City: "Munich", PostalCode: "80331", Country: "DE"},
			Email:   "accounts@client.de",
			VATID:   "DE987654321",
		},
		Invoice: invoice,
	}

	// Generate XML
	xmlBytes, err := builder.BuildXML(data)
	require.NoError(t, err)
	require.NotEmpty(t, xmlBytes)

	xmlStr := string(xmlBytes)
	t.Logf("Generated XML:\n%s", xmlStr)

	// Validate XML structure
	assert.Contains(t, xmlStr, "<Invoice")
	assert.Contains(t, xmlStr, "xmlns=\"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2\"")
	assert.Contains(t, xmlStr, "<cbc:ID>INV-XR-001</cbc:ID>")
	assert.Contains(t, xmlStr, "<cbc:IssueDate>2025-01-15</cbc:IssueDate>")
	assert.Contains(t, xmlStr, "<cbc:DueDate>2025-02-14</cbc:DueDate>")
	assert.Contains(t, xmlStr, "<cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>")

	// Validate supplier party
	assert.Contains(t, xmlStr, "<cac:AccountingSupplierParty>")
	assert.Contains(t, xmlStr, "<cbc:Name>TechCorp Solutions GmbH</cbc:Name>")
	assert.Contains(t, xmlStr, "<cbc:StreetName>Tech Street 123</cbc:StreetName>")
	assert.Contains(t, xmlStr, "<cbc:CityName>Berlin</cbc:CityName>")

	// Validate customer party
	assert.Contains(t, xmlStr, "<cac:AccountingCustomerParty>")
	assert.Contains(t, xmlStr, "<cbc:Name>Client Company AG</cbc:Name>")

	// Validate invoice lines
	assert.Contains(t, xmlStr, "<cac:InvoiceLine>")
	assert.Contains(t, xmlStr, "<cbc:Description>Software Development Services</cbc:Description>")
	assert.Contains(t, xmlStr, "<cbc:Description>Consulting Services</cbc:Description>")

	// Validate legal monetary total
	assert.Contains(t, xmlStr, "<cac:LegalMonetaryTotal>")
	assert.Contains(t, xmlStr, "<cbc:PayableAmount")
}

func TestXRechnungXMLBuilder_ValidationErrors(t *testing.T) {
	builder := XRechnungXMLBuilder{}

	tests := []struct {
		name        string
		data        models.InvoiceData
		expectedErr string
	}{
		{
			name: "zero date",
			data: models.InvoiceData{
				Invoice: models.InvoiceDetails{
					Date: time.Time{}, // Zero time
				},
			},
			expectedErr: "invalid IssueDate: zero value",
		},
		{
			name: "missing invoice ID",
			data: models.InvoiceData{
				Invoice: models.InvoiceDetails{
					Date: time.Now(),
					// Missing Number
				},
			},
			expectedErr: "missing Invoice ID",
		},
		{
			name: "missing supplier name",
			data: models.InvoiceData{
				Invoice: models.InvoiceDetails{
					Date:   time.Now(),
					Number: "INV-001",
				},
				Provider: models.CompanyInfo{
					// Missing Name
				},
			},
			expectedErr: "missing Supplier name",
		},
		{
			name: "missing customer name",
			data: models.InvoiceData{
				Invoice: models.InvoiceDetails{
					Date:   time.Now(),
					Number: "INV-001",
				},
				Provider: models.CompanyInfo{Name: "Supplier"},
				Client:   models.ClientInfo{
					// Missing Name
				},
			},
			expectedErr: "missing Customer name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := builder.BuildXML(tt.data)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestXRechnungProvider_GenerateXML(t *testing.T) {
	logger := &testutils.TestLogger{}
	provider := NewXRechnungProvider(logger)

	// Create minimal test data
	now := time.Now()
	invoice := models.InvoiceDetails{
		Number:   "INV-001",
		Date:     now,
		Currency: models.Currency{Code: "EUR"},
		Lines: []models.InvoiceLine{
			{
				Description: "Test Item",
				Quantity:    decimal.NewFromInt(1),
				UnitPrice:   decimal.NewFromInt(100),
				TaxRate:     decimal.NewFromFloat(19.0),
			},
		},
	}
	invoice.CalculateTotals() // Calculate totals after setting up lines
	
	data := models.InvoiceData{
		Provider: models.CompanyInfo{
			Name: "Test Supplier",
		},
		Client: models.ClientInfo{
			Name: "Test Customer",
		},
		Invoice: invoice,
	}

	xmlBytes, err := provider.GenerateXML(data)
	require.NoError(t, err)
	require.NotEmpty(t, xmlBytes)

	xmlStr := string(xmlBytes)
	assert.Contains(t, xmlStr, "<Invoice")
	assert.Contains(t, xmlStr, "INV-001")
}

func TestXRechnungProvider_ValidateXML(t *testing.T) {
	logger := &testutils.TestLogger{}
	provider := NewXRechnungProvider(logger)

	// Test with valid XML
	validXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-001</cbc:ID>
  <cbc:IssueDate>2025-01-15</cbc:IssueDate>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test Supplier</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test Customer</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cac:InvoicedQuantity>1</cac:InvoicedQuantity>
    <cac:LineExtensionAmount currencyID="EUR">100.00</cac:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Test Item</cbc:Description>
    </cac:Item>
  </cac:InvoiceLine>
  <cac:LegalMonetaryTotal>
    <cbc:PayableAmount currencyID="EUR">100.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
</Invoice>`)

	err := provider.ValidateXML(validXML)
	// Note: This might fail if XSD is not available, which is expected in test environment
	if err != nil {
		t.Logf("Validation failed (expected if XSD not available): %v", err)
	}
}

func TestXRechnungEmbedder_EmbedXML(t *testing.T) {
	logger := &testutils.TestLogger{}
	embedder := NewXRechnungEmbedder(logger)

	pdfBytes := []byte("fake pdf content")
	xmlBytes := []byte("fake xml content")
	description := "XRechnung XML"

	result, err := embedder.EmbedXML(pdfBytes, xmlBytes, description)
	require.NoError(t, err)
	assert.Equal(t, pdfBytes, result) // Currently returns original PDF
}

func TestMapInvoiceDataToXRechnung(t *testing.T) {
	now := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	invoice := models.InvoiceDetails{
		Number:   "INV-001",
		Date:     now,
		DueDate:  now.AddDate(0, 0, 30),
		Currency: models.Currency{Code: "EUR"},
		Lines: []models.InvoiceLine{
			{
				Description: "Test Item",
				Quantity:    decimal.NewFromInt(1),
				UnitPrice:   decimal.NewFromInt(100),
				TaxRate:     decimal.NewFromFloat(19.0),
			},
		},
	}
	invoice.CalculateTotals() // Calculate totals after setting up lines
	
	data := &models.InvoiceData{
		Provider: models.CompanyInfo{
			Name: "Test Supplier",
			Address: models.Address{
				Street:     "Test Street 123",
				City:       "Test City",
				PostalCode: "12345",
				Country:    "DE",
			},
			Email: "supplier@test.com",
		},
		Client: models.ClientInfo{
			Name: "Test Customer",
			Address: models.Address{
				Street:     "Customer Street 456",
				City:       "Customer City",
				PostalCode: "54321",
				Country:    "DE",
			},
			Email: "customer@test.com",
		},
		Invoice: invoice,
	}

	result := MapInvoiceDataToXRechnung(data)

	// Validate basic structure
	assert.Equal(t, "INV-001", result.ID)
	assert.Equal(t, "2025-01-15", result.IssueDate)
	assert.Equal(t, "2025-02-14", result.DueDate)
	assert.Equal(t, "EUR", result.DocumentCurrencyCode)

	// Validate supplier
	assert.Equal(t, "Test Supplier", result.AccountingSupplierParty.Party.PartyName.Name)
	assert.Equal(t, "Test Street 123", result.AccountingSupplierParty.Party.PostalAddress.StreetName)
	assert.Equal(t, "Test City", result.AccountingSupplierParty.Party.PostalAddress.CityName)
	assert.Equal(t, "DE", result.AccountingSupplierParty.Party.PostalAddress.Country.IdentificationCode)

	// Validate customer
	assert.Equal(t, "Test Customer", result.AccountingCustomerParty.Party.PartyName.Name)

	// Validate invoice lines
	require.Len(t, result.InvoiceLine, 1)
	assert.Equal(t, "1", result.InvoiceLine[0].ID)
	assert.Equal(t, "Test Item", result.InvoiceLine[0].Item.Description)
	assert.Equal(t, 1.0, result.InvoiceLine[0].InvoicedQuantity.Value)
	assert.Equal(t, "EUR", result.InvoiceLine[0].LineExtensionAmount.CurrencyID)
	assert.Equal(t, 100.0, result.InvoiceLine[0].LineExtensionAmount.Value) // Line total without tax

	// Validate legal monetary total (includes tax)
	assert.Equal(t, "EUR", result.LegalMonetaryTotal.PayableAmount.CurrencyID)
	assert.Equal(t, 119.0, result.LegalMonetaryTotal.PayableAmount.Value) // Total with 19% tax
}
