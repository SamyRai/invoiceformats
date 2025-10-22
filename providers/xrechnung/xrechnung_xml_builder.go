package xrechnung

import (
	"encoding/xml"
	"errors"
	"fmt"
	"invoiceformats/pkg/models"
	"os"
	"regexp"
)

// XRechnungXMLBuilder builds XRechnung-compliant XML invoices using UBL format.
type XRechnungXMLBuilder struct{}

// BuildXML implements the XML builder interface for XRechnung.
func (b XRechnungXMLBuilder) BuildXML(data models.InvoiceData) ([]byte, error) {
	// Check for zero date before mapping
	if data.Invoice.Date.IsZero() {
		return nil, errors.New("invalid IssueDate: zero value")
	}
	
	mapped := MapInvoiceDataToXRechnung(&data)
	
	// Input validation
	if mapped.ID == "" {
		return nil, errors.New("missing Invoice ID")
	}
	if mapped.IssueDate == "" {
		return nil, errors.New("missing IssueDate")
	}
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(mapped.IssueDate) {
		return nil, errors.New("invalid IssueDate format, expected YYYY-MM-DD")
	}
	if mapped.AccountingSupplierParty.Party.PartyName.Name == "" {
		return nil, errors.New("missing Supplier name")
	}
	if mapped.AccountingCustomerParty.Party.PartyName.Name == "" {
		return nil, errors.New("missing Customer name")
	}
	if mapped.LegalMonetaryTotal.PayableAmount.Value == 0 {
		return nil, errors.New("missing PayableAmount")
	}
	if mapped.DocumentCurrencyCode == "" {
		return nil, errors.New("missing DocumentCurrencyCode")
	}
	
	out, err := xml.MarshalIndent(mapped, "", "  ")
	if err != nil {
		return nil, err
	}
	
	// Write debug copy to /tmp for inspection
	_ = writeDebugXML("/tmp/xrechnung-debug.xml", out)
	return out, nil
}

// writeDebugXML writes xml bytes to path, ignoring errors (debug only)
func writeDebugXML(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}

// UBL Invoice XML structures for XRechnung

// UBLInvoiceXML is the root element for UBL Invoice (XRechnung format)
type UBLInvoiceXML struct {
	XMLName                   xml.Name                    `xml:"Invoice"`
	Xmlns                     string                      `xml:"xmlns,attr"`
	XmlnsCac                  string                      `xml:"xmlns:cac,attr"`
	XmlnsCbc                  string                      `xml:"xmlns:cbc,attr"`
	XmlnsCcts                 string                      `xml:"xmlns:ccts,attr"`
	XmlnsQdt                  string                      `xml:"xmlns:qdt,attr"`
	XmlnsUdt                  string                      `xml:"xmlns:udt,attr"`
	XmlnsXsi                  string                      `xml:"xmlns:xsi,attr"`
	XsiSchemaLocation         string                      `xml:"xsi:schemaLocation,attr"`
	ID                        string                      `xml:"cbc:ID"`
	IssueDate                 string                      `xml:"cbc:IssueDate"`
	DueDate                   string                      `xml:"cbc:DueDate,omitempty"`
	DocumentCurrencyCode      string                      `xml:"cbc:DocumentCurrencyCode"`
	AccountingSupplierParty   AccountingSupplierPartyXML  `xml:"cac:AccountingSupplierParty"`
	AccountingCustomerParty   AccountingCustomerPartyXML  `xml:"cac:AccountingCustomerParty"`
	InvoiceLine               []InvoiceLineXML            `xml:"cac:InvoiceLine"`
	LegalMonetaryTotal        LegalMonetaryTotalXML       `xml:"cac:LegalMonetaryTotal"`
}

// AccountingSupplierPartyXML represents the supplier party
type AccountingSupplierPartyXML struct {
	Party PartyXML `xml:"cac:Party"`
}

// AccountingCustomerPartyXML represents the customer party
type AccountingCustomerPartyXML struct {
	Party PartyXML `xml:"cac:Party"`
}

// PartyXML represents a party (supplier or customer)
type PartyXML struct {
	PartyName     PartyNameXML     `xml:"cac:PartyName"`
	PostalAddress PostalAddressXML `xml:"cac:PostalAddress"`
	Contact       ContactXML       `xml:"cac:Contact,omitempty"`
}

// PartyNameXML represents party name
type PartyNameXML struct {
	Name string `xml:"cbc:Name"`
}

// PostalAddressXML represents postal address
type PostalAddressXML struct {
	StreetName    string `xml:"cbc:StreetName,omitempty"`
	CityName      string `xml:"cbc:CityName,omitempty"`
	PostalZone    string `xml:"cbc:PostalZone,omitempty"`
	CountrySubentity string `xml:"cbc:CountrySubentity,omitempty"`
	Country       CountryXML `xml:"cac:Country"`
}

// CountryXML represents country information
type CountryXML struct {
	IdentificationCode string `xml:"cbc:IdentificationCode"`
}

// ContactXML represents contact information
type ContactXML struct {
	ElectronicMail string `xml:"cbc:ElectronicMail,omitempty"`
	Telephone      string `xml:"cbc:Telephone,omitempty"`
}

// InvoiceLineXML represents an invoice line item
type InvoiceLineXML struct {
	ID                string           `xml:"cbc:ID"`
	InvoicedQuantity  QuantityXML      `xml:"cac:InvoicedQuantity"`
	LineExtensionAmount AmountXML      `xml:"cac:LineExtensionAmount"`
	Item              ItemXML          `xml:"cac:Item"`
	Price             PriceXML          `xml:"cac:Price"`
}

// QuantityXML represents quantity information
type QuantityXML struct {
	UnitCode string  `xml:"unitCode,attr,omitempty"`
	Value    float64 `xml:",chardata"`
}

// AmountXML represents monetary amounts
type AmountXML struct {
	CurrencyID string  `xml:"currencyID,attr"`
	Value      float64 `xml:",chardata"`
}

// ItemXML represents item information
type ItemXML struct {
	Description string `xml:"cbc:Description"`
}

// PriceXML represents price information
type PriceXML struct {
	PriceAmount AmountXML `xml:"cac:PriceAmount"`
}

// LegalMonetaryTotalXML represents legal monetary totals
type LegalMonetaryTotalXML struct {
	LineExtensionAmount AmountXML `xml:"cbc:LineExtensionAmount"`
	TaxExclusiveAmount  AmountXML `xml:"cbc:TaxExclusiveAmount"`
	TaxInclusiveAmount  AmountXML `xml:"cbc:TaxInclusiveAmount"`
	PayableAmount       AmountXML `xml:"cbc:PayableAmount"`
}

// MapInvoiceDataToXRechnung maps models.InvoiceData to UBLInvoiceXML
func MapInvoiceDataToXRechnung(data *models.InvoiceData) UBLInvoiceXML {
	inv := data.Invoice
	
	// Create invoice lines
	lines := make([]InvoiceLineXML, len(inv.Lines))
	for i, line := range inv.Lines {
		lines[i] = InvoiceLineXML{
			ID: fmt.Sprintf("%d", i+1), // Line ID as string
			InvoicedQuantity: QuantityXML{
				Value: line.Quantity.InexactFloat64(),
			},
			LineExtensionAmount: AmountXML{
				CurrencyID: inv.Currency.Code,
				Value:     line.Total.Sub(line.TaxAmount).InexactFloat64(), // Line amount before tax
			},
			Item: ItemXML{
				Description: line.Description,
			},
			Price: PriceXML{
				PriceAmount: AmountXML{
					CurrencyID: inv.Currency.Code,
					Value:     line.UnitPrice.InexactFloat64(),
				},
			},
		}
	}
	
	// Create supplier party
	supplierParty := AccountingSupplierPartyXML{
		Party: PartyXML{
			PartyName: PartyNameXML{
				Name: data.Provider.Name,
			},
			PostalAddress: PostalAddressXML{
				StreetName: data.Provider.Address.Street,
				CityName:   data.Provider.Address.City,
				PostalZone: data.Provider.Address.PostalCode,
				Country: CountryXML{
					IdentificationCode: data.Provider.Address.Country,
				},
			},
			Contact: ContactXML{
				ElectronicMail: data.Provider.Email,
			},
		},
	}
	
	// Create customer party
	customerParty := AccountingCustomerPartyXML{
		Party: PartyXML{
			PartyName: PartyNameXML{
				Name: data.Client.Name,
			},
			PostalAddress: PostalAddressXML{
				StreetName: data.Client.Address.Street,
				CityName:   data.Client.Address.City,
				PostalZone: data.Client.Address.PostalCode,
				Country: CountryXML{
					IdentificationCode: data.Client.Address.Country,
				},
			},
			Contact: ContactXML{
				ElectronicMail: data.Client.Email,
			},
		},
	}
	
	// Create legal monetary total
	legalTotal := LegalMonetaryTotalXML{
		LineExtensionAmount: AmountXML{
			CurrencyID: inv.Currency.Code,
			Value:     inv.Subtotal.InexactFloat64(),
		},
		TaxExclusiveAmount: AmountXML{
			CurrencyID: inv.Currency.Code,
			Value:     inv.Subtotal.InexactFloat64(),
		},
		TaxInclusiveAmount: AmountXML{
			CurrencyID: inv.Currency.Code,
			Value:     inv.GrandTotal.InexactFloat64(),
		},
		PayableAmount: AmountXML{
			CurrencyID: inv.Currency.Code,
			Value:     inv.GrandTotal.InexactFloat64(),
		},
	}
	
	// Format dates
	issueDate := inv.Date.Format("2006-01-02")
	dueDate := ""
	if !inv.DueDate.IsZero() {
		dueDate = inv.DueDate.Format("2006-01-02")
	}
	
	return UBLInvoiceXML{
		Xmlns:                   "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
		XmlnsCac:                "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
		XmlnsCbc:                "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
		XmlnsCcts:               "urn:un:unece:uncefact:documentation:2",
		XmlnsQdt:                "urn:oasis:names:specification:ubl:schema:xsd:QualifiedDatatypes-2",
		XmlnsUdt:                "urn:un:unece:uncefact:data:specification:UnqualifiedDataTypesSchemaModule:2",
		XmlnsXsi:                "http://www.w3.org/2001/XMLSchema-instance",
		XsiSchemaLocation:       "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2 http://docs.oasis-open.org/ubl/os-UBL-2.1/xsd/maindoc/UBL-Invoice-2.1.xsd",
		ID:                      inv.Number,
		IssueDate:               issueDate,
		DueDate:                 dueDate,
		DocumentCurrencyCode:    inv.Currency.Code,
		AccountingSupplierParty: supplierParty,
		AccountingCustomerParty: customerParty,
		InvoiceLine:             lines,
		LegalMonetaryTotal:      legalTotal,
	}
}
