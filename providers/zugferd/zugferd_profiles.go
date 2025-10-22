package zugferd

import (
	"encoding/xml"
	"invoiceformats/pkg/models"
)

// ZUGFeRDProfile represents different ZUGFeRD compliance levels
type ZUGFeRDProfile string

const (
	ProfileMinimum  ZUGFeRDProfile = "MINIMUM"
	ProfileBasicWL  ZUGFeRDProfile = "BASIC WL"
	ProfileBasic    ZUGFeRDProfile = "BASIC"
	ProfileEN16931  ZUGFeRDProfile = "EN16931"
	ProfileComfort  ZUGFeRDProfile = "COMFORT"
	ProfileExtended ZUGFeRDProfile = "EXTENDED"
)

// ProfileRequirements defines what fields are required for each profile
type ProfileRequirements struct {
	RequiresAddresses     bool
	RequiresContactInfo   bool
	RequiresBankDetails   bool
	RequiresTaxDetails    bool
	RequiresDeliveryInfo   bool
	RequiresPaymentTerms  bool
	RequiresLineItemCodes bool
	RequiresDiscounts     bool
	RequiresCharges       bool
	RequiresAllowances    bool
}

// GetProfileRequirements returns requirements for each ZUGFeRD profile
func GetProfileRequirements(profile ZUGFeRDProfile) ProfileRequirements {
	switch profile {
	case ProfileMinimum:
		return ProfileRequirements{
			RequiresAddresses:     false,
			RequiresContactInfo:  false,
			RequiresBankDetails:  false,
			RequiresTaxDetails:   false,
			RequiresDeliveryInfo: false,
			RequiresPaymentTerms: false,
			RequiresLineItemCodes: false,
			RequiresDiscounts:    false,
			RequiresCharges:      false,
			RequiresAllowances:   false,
		}
	case ProfileBasicWL:
		return ProfileRequirements{
			RequiresAddresses:     false,
			RequiresContactInfo:  false,
			RequiresBankDetails:  false,
			RequiresTaxDetails:   false,
			RequiresDeliveryInfo: false,
			RequiresPaymentTerms: false,
			RequiresLineItemCodes: false,
			RequiresDiscounts:    false,
			RequiresCharges:      false,
			RequiresAllowances:   false,
		}
	case ProfileBasic:
		return ProfileRequirements{
			RequiresAddresses:     false,
			RequiresContactInfo:  false,
			RequiresBankDetails:  false,
			RequiresTaxDetails:   false,
			RequiresDeliveryInfo: false,
			RequiresPaymentTerms: false,
			RequiresLineItemCodes: false,
			RequiresDiscounts:    false,
			RequiresCharges:      false,
			RequiresAllowances:   false,
		}
	case ProfileEN16931:
		return ProfileRequirements{
			RequiresAddresses:     true,
			RequiresContactInfo:  true,
			RequiresBankDetails:  true,
			RequiresTaxDetails:   true,
			RequiresDeliveryInfo: true,
			RequiresPaymentTerms: true,
			RequiresLineItemCodes: true,
			RequiresDiscounts:    false,
			RequiresCharges:      false,
			RequiresAllowances:   false,
		}
	case ProfileComfort:
		return ProfileRequirements{
			RequiresAddresses:     true,
			RequiresContactInfo:  true,
			RequiresBankDetails:  true,
			RequiresTaxDetails:   true,
			RequiresDeliveryInfo: true,
			RequiresPaymentTerms: true,
			RequiresLineItemCodes: true,
			RequiresDiscounts:    true,
			RequiresCharges:      true,
			RequiresAllowances:   true,
		}
	case ProfileExtended:
		return ProfileRequirements{
			RequiresAddresses:     true,
			RequiresContactInfo:  true,
			RequiresBankDetails:  true,
			RequiresTaxDetails:   true,
			RequiresDeliveryInfo: true,
			RequiresPaymentTerms: true,
			RequiresLineItemCodes: true,
			RequiresDiscounts:    true,
			RequiresCharges:      true,
			RequiresAllowances:   true,
		}
	default:
		return ProfileRequirements{}
	}
}

// Extended ZUGFeRD XML structures for different profiles

// ZUGFeRDInvoiceXMLExtended is the root for extended ZUGFeRD invoices
type ZUGFeRDInvoiceXMLExtended struct {
	XMLName     xml.Name                               `xml:"rsm:CrossIndustryInvoice"`
	XmlnsRsm    string                                 `xml:"xmlns:rsm,attr"`
	XmlnsRam    string                                 `xml:"xmlns:ram,attr"`
	XmlnsUdt    string                                 `xml:"xmlns:udt,attr"`
	Context     DocumentContextXML                     `xml:"rsm:ExchangedDocumentContext"`
	Document    DocumentXML                            `xml:"rsm:ExchangedDocument"`
	Transaction SupplyChainTradeTransactionXMLExtended `xml:"rsm:SupplyChainTradeTransaction"`
}

// DocumentContextXMLExtended for extended context parameters
type DocumentContextXMLExtended struct {
	GuidelineID string `xml:"ram:GuidelineSpecifiedDocumentContextParameter>ram:ID"`
	TestIndicator string `xml:"ram:TestIndicator,omitempty"`
	BusinessProcessType string `xml:"ram:BusinessProcessType,omitempty"`
}

// DocumentXMLExtended for extended document information
type DocumentXMLExtended struct {
	ID        string      `xml:"ram:ID"`
	IssueDate DateTimeXML `xml:"ram:IssueDateTime"`
	TypeCode  string      `xml:"ram:TypeCode,omitempty"`
	Note      string      `xml:"ram:Note,omitempty"`
}

// SupplyChainTradeTransactionXMLExtended for extended line items
type SupplyChainTradeTransactionXMLExtended struct {
	LineItems  []LineItemXMLExtended      `xml:"ram:IncludedSupplyChainTradeLineItem"`
	Agreement  TradeAgreementXMLExtended  `xml:"ram:ApplicableHeaderTradeAgreement"`
	Delivery   TradeDeliveryXMLExtended   `xml:"ram:ApplicableHeaderTradeDelivery"`
	Settlement TradeSettlementXMLExtended `xml:"ram:ApplicableHeaderTradeSettlement"`
}

// TradeAgreementXMLExtended for extended seller/buyer details
type TradeAgreementXMLExtended struct {
	Seller TradePartyXMLExtended `xml:"ram:SellerTradeParty"`
	Buyer  TradePartyXMLExtended `xml:"ram:BuyerTradeParty"`
	BuyerReference string `xml:"ram:BuyerReference,omitempty"`
	SellerReference string `xml:"ram:SellerReference,omitempty"`
}

// TradePartyXMLExtended for extended party information
type TradePartyXMLExtended struct {
	Name        string                    `xml:"ram:Name"`
	VATID       string                    `xml:"ram:SpecifiedTaxRegistration>ram:ID,omitempty"`
	Address     *AddressXMLExtended       `xml:"ram:PostalTradeAddress,omitempty"`
	Contact     *ContactXMLExtended       `xml:"ram:DefinedTradeContact,omitempty"`
	BankDetails *BankDetailsXMLExtended   `xml:"ram:SpecifiedTradeSettlementFinancialAccount,omitempty"`
}

// AddressXMLExtended for detailed address information
type AddressXMLExtended struct {
	Street     string `xml:"ram:LineOne,omitempty"`
	City       string `xml:"ram:CityName,omitempty"`
	PostalCode string `xml:"ram:PostalCode,omitempty"`
	Country    string `xml:"ram:CountryID,omitempty"`
	State      string `xml:"ram:CountrySubDivisionName,omitempty"`
}

// ContactXMLExtended for contact information
type ContactXMLExtended struct {
	PersonName string `xml:"ram:PersonName,omitempty"`
	Phone      string `xml:"ram:TelephoneUniversalCommunication>ram:CompleteNumber,omitempty"`
	Email      string `xml:"ram:EmailURIUniversalCommunication>ram:URIID,omitempty"`
}

// BankDetailsXMLExtended for bank account information
type BankDetailsXMLExtended struct {
	IBAN        string `xml:"ram:IBANID,omitempty"`
	BIC         string `xml:"ram:BICID,omitempty"`
	BankName    string `xml:"ram:BankName,omitempty"`
	AccountName string `xml:"ram:AccountName,omitempty"`
}

// TradeDeliveryXMLExtended for delivery information
type TradeDeliveryXMLExtended struct {
	DeliveryDate     *DateTimeXML `xml:"ram:ActualDeliverySupplyChainEvent>ram:OccurrenceDateTime,omitempty"`
	DeliveryAddress  *AddressXMLExtended `xml:"ram:DeliveryTradeParty>ram:PostalTradeAddress,omitempty"`
	DeliveryTerms    string `xml:"ram:DeliveryTerms,omitempty"`
}

// TradeSettlementXMLExtended for extended settlement information
type TradeSettlementXMLExtended struct {
	CurrencyCode string                                    `xml:"ram:InvoiceCurrencyCode"`
	PaymentTerms  *PaymentTermsXMLExtended                 `xml:"ram:SpecifiedTradePaymentTerms,omitempty"`
	MonetarySum   TradeSettlementHeaderMonetarySummationXMLExtended `xml:"ram:SpecifiedTradeSettlementHeaderMonetarySummation"`
	TaxDetails    []TaxDetailsXMLExtended                  `xml:"ram:ApplicableTradeTax,omitempty"`
	Allowances    []AllowanceChargeXMLExtended              `xml:"ram:SpecifiedTradeAllowanceCharge,omitempty"`
}

// PaymentTermsXMLExtended for payment terms
type PaymentTermsXMLExtended struct {
	PaymentMeans string `xml:"ram:PaymentMeansCode,omitempty"`
	DueDate      string `xml:"ram:DueDateDateTime,omitempty"`
	Description  string `xml:"ram:Description,omitempty"`
}

// TaxDetailsXMLExtended for tax information
type TaxDetailsXMLExtended struct {
	TypeCode     string `xml:"ram:TypeCode,omitempty"`
	CategoryCode string `xml:"ram:CategoryCode,omitempty"`
	Rate         string `xml:"ram:RateApplicablePercent,omitempty"`
	BaseAmount   string `xml:"ram:BasisAmount,omitempty"`
	TaxAmount    string `xml:"ram:CalculatedAmount,omitempty"`
}

// AllowanceChargeXMLExtended for allowances and charges
type AllowanceChargeXMLExtended struct {
	Indicator   string `xml:"ram:ChargeIndicator,omitempty"`
	Reason      string `xml:"ram:Reason,omitempty"`
	Amount      string `xml:"ram:ActualAmount,omitempty"`
	BaseAmount  string `xml:"ram:BasisAmount,omitempty"`
	Percentage  string `xml:"ram:CalculationPercent,omitempty"`
}

// TradeSettlementHeaderMonetarySummationXMLExtended for extended monetary totals
type TradeSettlementHeaderMonetarySummationXMLExtended struct {
	LineTotalAmount     string `xml:"ram:LineTotalAmount,omitempty"`
	TaxBasisTotalAmount string `xml:"ram:TaxBasisTotalAmount,omitempty"`
	TaxTotalAmount      string `xml:"ram:TaxTotalAmount,omitempty"`
	AllowanceTotalAmount string `xml:"ram:AllowanceTotalAmount,omitempty"`
	ChargeTotalAmount   string `xml:"ram:ChargeTotalAmount,omitempty"`
	GrandTotal          string `xml:"ram:GrandTotalAmount"`
	PrepaidAmount       string `xml:"ram:PrepaidAmount,omitempty"`
	DuePayableAmount    string `xml:"ram:DuePayableAmount,omitempty"`
}

// LineItemXMLExtended for extended line items
type LineItemXMLExtended struct {
	LineID      string                    `xml:"ram:AssociatedDocumentLineDocument>ram:LineID,omitempty"`
	Description string                    `xml:"ram:AssociatedDocumentLineDocument>ram:IncludedNote>ram:Content"`
	Quantity    float64                   `xml:"ram:SpecifiedLineTradeDelivery>ram:BilledQuantity"`
	UnitPrice   string                    `xml:"ram:SpecifiedLineTradeSettlement>ram:SpecifiedTradeSettlementLineMonetarySummation>ram:LineTotalAmount"`
	ProductCode string                    `xml:"ram:SpecifiedTradeProduct>ram:GlobalID,omitempty"`
	TaxDetails  []TaxDetailsXMLExtended   `xml:"ram:SpecifiedLineTradeSettlement>ram:ApplicableTradeTax,omitempty"`
	Allowances  []AllowanceChargeXMLExtended `xml:"ram:SpecifiedLineTradeSettlement>ram:SpecifiedTradeAllowanceCharge,omitempty"`
}

// MapInvoiceDataToZUGFeRDProfile maps models.InvoiceData to appropriate ZUGFeRD profile
func MapInvoiceDataToZUGFeRDProfile(data *models.InvoiceData, profile ZUGFeRDProfile) interface{} {
	requirements := GetProfileRequirements(profile)
	
	switch profile {
	case ProfileMinimum, ProfileBasicWL, ProfileBasic:
		return MapInvoiceDataToZUGFeRD_Working(data)
	case ProfileEN16931:
		return MapInvoiceDataToZUGFeRD_EN16931(data, requirements)
	case ProfileComfort:
		return MapInvoiceDataToZUGFeRD_Comfort(data, requirements)
	case ProfileExtended:
		return MapInvoiceDataToZUGFeRD_Extended(data, requirements)
	default:
		return MapInvoiceDataToZUGFeRD_Working(data)
	}
}

// MapInvoiceDataToZUGFeRD_EN16931 maps to EN16931 profile
func MapInvoiceDataToZUGFeRD_EN16931(data *models.InvoiceData, requirements ProfileRequirements) ZUGFeRDInvoiceXMLExtended {
	inv := data.Invoice
	
	// Create extended line items
	lineItems := make([]LineItemXMLExtended, len(inv.Lines))
	for i, line := range inv.Lines {
		lineItems[i] = LineItemXMLExtended{
			LineID:      string(rune(i + 1)),
			Description: line.Description,
			Quantity:    line.Quantity.InexactFloat64(),
			UnitPrice:   line.UnitPrice.StringFixed(2),
			ProductCode: line.ProductCode,
		}
	}
	
	// Create extended agreement
	agreement := TradeAgreementXMLExtended{
		Seller: TradePartyXMLExtended{
			Name:  data.Provider.Name,
			VATID: data.Provider.VATID,
			Address: &AddressXMLExtended{
				Street:     data.Provider.Address.Street,
				City:       data.Provider.Address.City,
				PostalCode: data.Provider.Address.PostalCode,
				Country:    data.Provider.Address.Country,
			},
			Contact: &ContactXMLExtended{
				PersonName: data.Provider.ContactPerson,
				Phone:      data.Provider.Phone,
				Email:      data.Provider.Email,
			},
		},
		Buyer: TradePartyXMLExtended{
			Name:  data.Client.Name,
			VATID: data.Client.VATID,
			Address: &AddressXMLExtended{
				Street:     data.Client.Address.Street,
				City:       data.Client.Address.City,
				PostalCode: data.Client.Address.PostalCode,
				Country:    data.Client.Address.Country,
			},
			Contact: &ContactXMLExtended{
				PersonName: data.Client.ContactPerson,
				Phone:      data.Client.Phone,
				Email:      data.Client.Email,
			},
		},
	}
	
	// Create extended settlement
	settlement := TradeSettlementXMLExtended{
		CurrencyCode: inv.Currency.Code,
		PaymentTerms: &PaymentTermsXMLExtended{
			PaymentMeans: "42", // Bank transfer
			DueDate:      inv.DueDate.Format("20060102"),
			Description:  "Payment within 30 days",
		},
		MonetarySum: TradeSettlementHeaderMonetarySummationXMLExtended{
			LineTotalAmount:     inv.Subtotal.StringFixed(2),
			TaxBasisTotalAmount: inv.Subtotal.StringFixed(2),
			TaxTotalAmount:      inv.TotalTax.StringFixed(2),
			GrandTotal:          inv.GrandTotal.StringFixed(2),
		},
	}
	
	return ZUGFeRDInvoiceXMLExtended{
		XmlnsRsm: "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100",
		XmlnsRam: "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100",
		XmlnsUdt: "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100",
		Context: DocumentContextXML{
			GuidelineID: string(ProfileEN16931),
		},
		Document: DocumentXML{
			ID:        inv.Number,
			IssueDate: DateTimeXML{DateString: inv.Date.Format("20060102")},
		},
		Transaction: SupplyChainTradeTransactionXMLExtended{
			LineItems:  lineItems,
			Agreement:  agreement,
			Delivery:  TradeDeliveryXMLExtended{},
			Settlement: settlement,
		},
	}
}

// MapInvoiceDataToZUGFeRD_Comfort maps to COMFORT profile
func MapInvoiceDataToZUGFeRD_Comfort(data *models.InvoiceData, requirements ProfileRequirements) ZUGFeRDInvoiceXMLExtended {
	// Start with EN16931 base
	base := MapInvoiceDataToZUGFeRD_EN16931(data, requirements)
	
	// Add COMFORT-specific features
	// TODO: Add discounts, charges, allowances
	// TODO: Add more detailed tax information
	// TODO: Add delivery information
	
	return base
}

// MapInvoiceDataToZUGFeRD_Extended maps to EXTENDED profile
func MapInvoiceDataToZUGFeRD_Extended(data *models.InvoiceData, requirements ProfileRequirements) ZUGFeRDInvoiceXMLExtended {
	// Start with COMFORT base
	base := MapInvoiceDataToZUGFeRD_Comfort(data, requirements)
	
	// Add EXTENDED-specific features
	// TODO: Add all possible fields
	// TODO: Add custom extensions
	// TODO: Add additional business information
	
	return base
}
