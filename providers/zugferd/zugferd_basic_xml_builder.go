package zugferd

import (
	"encoding/xml"
	"errors"
	"invoiceformats/pkg/models"
	"os"
	"regexp"
)

// ZUGFeRDBasicXMLBuilder builds BASIC profile ZUGFeRD XML invoices using domain-owned types.
type ZUGFeRDBasicXMLBuilder struct{}

// BuildXML implements interfaces.ZUGFeRDInvoiceXMLBuilder and takes models.InvoiceData directly.
func (b ZUGFeRDBasicXMLBuilder) BuildXML(data models.InvoiceData) ([]byte, error) {
	// Check for zero date before mapping
	if data.Invoice.Date.IsZero() {
		return nil, errors.New("invalid IssueDate: zero value")
	}
	mapped := MapInvoiceDataToZUGFeRD_Working(&data)
	// Input validation
	if mapped.Context.GuidelineID == "" {
		return nil, errors.New("missing Profile (GuidelineID)")
	}
	if mapped.Transaction.Agreement.Seller.Name == "" {
		return nil, errors.New("missing Seller name")
	}
	if mapped.Transaction.Agreement.Buyer.Name == "" {
		return nil, errors.New("missing Buyer name")
	}
	if mapped.Document.ID == "" {
		return nil, errors.New("missing DocumentID")
	}
	if mapped.Document.IssueDate.DateString == "" {
		return nil, errors.New("missing IssueDate")
	}
	if !regexp.MustCompile(`^\d{8}$`).MatchString(mapped.Document.IssueDate.DateString) {
		return nil, errors.New("invalid IssueDate format, expected YYYYMMDD")
	}
	if mapped.Transaction.Settlement.MonetarySum.GrandTotal == "" {
		return nil, errors.New("missing GrandTotal")
	}
	if mapped.Transaction.Settlement.CurrencyCode == "" {
		return nil, errors.New("missing Currency")
	}
	out, err := xml.MarshalIndent(mapped, "", "  ")
	if err != nil {
		return nil, err
	}
	// Write debug copy to /tmp for inspection
	_ = writeDebugXML("/tmp/zugferd-debug.xml", out)
	return out, nil
}

// writeDebugXML writes xml bytes to path, ignoring errors (debug only)
func writeDebugXML(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
