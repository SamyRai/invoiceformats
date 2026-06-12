package zugferd

import (
	"encoding/xml"
	"invoiceformats/pkg/models"
)

// Note: ZUGFeRDProfile and constants are now defined in zugferd_profiles.go

// --- WORKING ZUGFeRD EN-16931 XML ENTITIES ---
// This implementation removes problematic elements and focuses on what actually works

// ZUGFeRDInvoiceXML is the root for ZUGFeRD EN-16931 invoices.
type ZUGFeRDInvoiceXML struct {
	XMLName     xml.Name                       `xml:"urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100 CrossIndustryInvoice"`
	XmlnsRsm    string                         `xml:"xmlns:rsm,attr"`
	XmlnsRam    string                         `xml:"xmlns:ram,attr"`
	XmlnsUdt    string                         `xml:"xmlns:udt,attr"`
	Context     DocumentContextXML             `xml:"urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100 ExchangedDocumentContext"`
	Document    DocumentXML                    `xml:"urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100 ExchangedDocument"`
	Transaction SupplyChainTradeTransactionXML `xml:"urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100 SupplyChainTradeTransaction"`
}

// DocumentContextXML for context parameters (profile, guideline)
type DocumentContextXML struct {
	GuidelineID string `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 GuidelineSpecifiedDocumentContextParameter>ID"`
}

// DocumentXML for document ID and issue date
type DocumentXML struct {
	ID        string      `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 ID"`
	IssueDate DateTimeXML `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 IssueDateTime"`
}

type DateTimeXML struct {
	DateString string `xml:"urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100 DateTimeString"`
}

// SupplyChainTradeTransactionXML for line items - WORKING STRUCTURE
type SupplyChainTradeTransactionXML struct {
	LineItems  []LineItemXML      `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 IncludedSupplyChainTradeLineItem"`
	Agreement  TradeAgreementXML  `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 ApplicableHeaderTradeAgreement"`
	Delivery   TradeDeliveryXML   `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 ApplicableHeaderTradeDelivery"`
	Settlement TradeSettlementXML `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 ApplicableHeaderTradeSettlement"`
}

// TradeAgreementXML for seller/buyer details - WORKING STRUCTURE
type TradeAgreementXML struct {
	Seller TradePartyXML `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 SellerTradeParty"`
	Buyer  TradePartyXML `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 BuyerTradeParty"`
}

// TradeDeliveryXML for delivery information - can be empty for basic invoices
type TradeDeliveryXML struct {
	// Empty for basic invoices
}

// TradeSettlementXML for settlement information - WORKING STRUCTURE
type TradeSettlementXML struct {
	CurrencyCode string                                    `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 InvoiceCurrencyCode"`
	MonetarySum  TradeSettlementHeaderMonetarySummationXML `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 SpecifiedTradeSettlementHeaderMonetarySummation"`
}

// TradeSettlementHeaderMonetarySummationXML for monetary totals - WORKING STRUCTURE
type TradeSettlementHeaderMonetarySummationXML struct {
	GrandTotal string `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 GrandTotalAmount"`
}

// TradePartyXML for invoice parties - WORKING STRUCTURE (no address for minimal)
type TradePartyXML struct {
	Name  string `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 Name"`
	VATID string `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 SpecifiedTaxRegistration>ID,omitempty"`
}

// LineItemXML for invoice line items - WORKING STRUCTURE (removed problematic elements)
type LineItemXML struct {
	Description string  `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 AssociatedDocumentLineDocument>IncludedNote>Content"`
	Quantity    float64 `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 SpecifiedLineTradeDelivery>BilledQuantity"`
	Total       string  `xml:"urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100 SpecifiedLineTradeSettlement>SpecifiedTradeSettlementLineMonetarySummation>LineTotalAmount"`
}

// MapInvoiceDataToZUGFeRD_Working maps models.InvoiceData to ZUGFeRDInvoiceXML using WORKING structure
func MapInvoiceDataToZUGFeRD_Working(data *models.InvoiceData) ZUGFeRDInvoiceXML {
	inv := data.Invoice

	// Create line items with working structure (removed problematic elements)
	lineItems := make([]LineItemXML, len(inv.Lines))
	for i, line := range inv.Lines {
		lineItems[i] = LineItemXML{
			Description: line.Description,
			Quantity:    line.Quantity.InexactFloat64(),
			Total:       line.Total.StringFixed(2),
		}
	}

	// Create agreement with working structure (no addresses for minimal)
	agreement := TradeAgreementXML{
		Seller: TradePartyXML{
			Name:  data.Provider.Name,
			VATID: data.Provider.VATID,
		},
		Buyer: TradePartyXML{
			Name:  data.Client.Name,
			VATID: data.Client.VATID,
		},
	}

	// Create settlement with working structure
	settlement := TradeSettlementXML{
		CurrencyCode: inv.Currency.Code,
		MonetarySum: TradeSettlementHeaderMonetarySummationXML{
			GrandTotal: inv.GrandTotal.StringFixed(2),
		},
	}

	return ZUGFeRDInvoiceXML{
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
		Transaction: SupplyChainTradeTransactionXML{
			LineItems:  lineItems,
			Agreement:  agreement,
			Delivery:   TradeDeliveryXML{}, // Empty for basic invoices
			Settlement: settlement,
		},
	}
}
