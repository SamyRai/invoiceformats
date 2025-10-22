package zugferd

import (
	"encoding/xml"
	"errors"
	"invoiceformats/pkg/models"
)

// ZUGFeRDProfileBuilder builds ZUGFeRD XML invoices for different profiles
type ZUGFeRDProfileBuilder struct {
	Profile ZUGFeRDProfile
}

// NewZUGFeRDProfileBuilder creates a new profile-aware builder
func NewZUGFeRDProfileBuilder(profile ZUGFeRDProfile) *ZUGFeRDProfileBuilder {
	return &ZUGFeRDProfileBuilder{
		Profile: profile,
	}
}

// BuildXML implements the XML builder interface for different ZUGFeRD profiles
func (b *ZUGFeRDProfileBuilder) BuildXML(data models.InvoiceData) ([]byte, error) {
	// Check for zero date before mapping
	if data.Invoice.Date.IsZero() {
		return nil, errors.New("invalid IssueDate: zero value")
	}

	// Validate profile requirements
	requirements := GetProfileRequirements(b.Profile)
	if err := b.validateProfileRequirements(data, requirements); err != nil {
		return nil, err
	}

	// Map data to appropriate profile structure
	mapped := MapInvoiceDataToZUGFeRDProfile(&data, b.Profile)

	// Generate XML
	var xmlData []byte
	var err error

	switch b.Profile {
	case ProfileMinimum, ProfileBasicWL, ProfileBasic:
		xmlData, err = xml.MarshalIndent(mapped, "", "  ")
	case ProfileEN16931, ProfileComfort, ProfileExtended:
		xmlData, err = xml.MarshalIndent(mapped, "", "  ")
	default:
		return nil, errors.New("unsupported ZUGFeRD profile")
	}

	if err != nil {
		return nil, err
	}

	// Write debug copy to /tmp for inspection
	_ = writeDebugXML("/tmp/zugferd-"+string(b.Profile)+"-debug.xml", xmlData)
	return xmlData, nil
}

// validateProfileRequirements validates that the invoice data meets profile requirements
func (b *ZUGFeRDProfileBuilder) validateProfileRequirements(data models.InvoiceData, requirements ProfileRequirements) error {
	// Basic validations for all profiles
	if data.Invoice.Number == "" {
		return errors.New("missing invoice number")
	}
	if data.Provider.Name == "" {
		return errors.New("missing supplier name")
	}
	if data.Client.Name == "" {
		return errors.New("missing customer name")
	}
	if data.Invoice.Currency.Code == "" {
		return errors.New("missing currency")
	}

	// Profile-specific validations
	if requirements.RequiresAddresses {
		if data.Provider.Address.Street == "" || data.Provider.Address.City == "" {
			return errors.New("supplier address required for " + string(b.Profile) + " profile")
		}
		if data.Client.Address.Street == "" || data.Client.Address.City == "" {
			return errors.New("customer address required for " + string(b.Profile) + " profile")
		}
	}

	if requirements.RequiresContactInfo {
		if data.Provider.Email == "" && data.Provider.Phone == "" {
			return errors.New("supplier contact information required for " + string(b.Profile) + " profile")
		}
	}

	if requirements.RequiresBankDetails {
		if data.Provider.BankDetails.IBAN == "" {
			return errors.New("supplier bank details required for " + string(b.Profile) + " profile")
		}
	}

	if requirements.RequiresTaxDetails {
		if data.Provider.VATID == "" {
			return errors.New("supplier VAT ID required for " + string(b.Profile) + " profile")
		}
	}

	if requirements.RequiresPaymentTerms {
		if data.Invoice.DueDate.IsZero() {
			return errors.New("payment due date required for " + string(b.Profile) + " profile")
		}
	}

	return nil
}

// Note: writeDebugXML is already defined in zugferd_basic_xml_builder.go
