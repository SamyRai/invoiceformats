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
	mapped := MapInvoiceDataToZUGFeRD(&data)
	// Ensure convenience pointers are populated to avoid nil dereference
	mapped.Agreement = &mapped.Transaction.Agreement
	mapped.Settlement = &mapped.Transaction.Settlement
	// Input validation (copied from old BuildXML)
	if mapped.Context.GuidelineID == "" {
		return nil, errors.New("missing Profile (GuidelineID)")
	}
	if mapped.Agreement.Seller.Name == "" {
		return nil, errors.New("missing Seller name")
	}
	if mapped.Agreement.Buyer.Name == "" {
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
	if mapped.Settlement.GrandTotal == "" {
		return nil, errors.New("missing GrandTotal")
	}
	if mapped.Settlement.Currency == "" {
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
