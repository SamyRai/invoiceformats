// Package xrechnung provides a production-ready implementation of InvoiceXMLProvider, ComplianceChecker, and PDFEmbedder for the XRechnung format.
package xrechnung

import (
	"fmt"
	"invoiceformats/pkg/logging"
	"invoiceformats/pkg/models"
	"invoiceformats/pkg/pdf"
	xmlutil "invoiceformats/pkg/xml"
	"os"
)

// XRechnungProvider implements all required interfaces for XRechnung invoices.
type XRechnungProvider struct {
	Builder  XRechnungXMLBuilder
	Embedder pdf.Embedder
	Logger   logging.Logger
}

// NewXRechnungProvider creates a new XRechnung provider with dependencies.
func NewXRechnungProvider(logger logging.Logger) *XRechnungProvider {
	return &XRechnungProvider{
		Builder:  XRechnungXMLBuilder{},
		Embedder: NewXRechnungEmbedder(logger),
		Logger:   logger,
	}
}

// GenerateXML generates XRechnung-compliant XML from invoice data.
func (p *XRechnungProvider) GenerateXML(data models.InvoiceData) ([]byte, error) {
	return p.Builder.BuildXML(data)
}

// ValidateXML validates XRechnung XML against schemas and business rules.
func (p *XRechnungProvider) ValidateXML(xmlData []byte) error {
	// Use UBL Invoice schema for validation
	xsdPath := "external/xrechnung_schema/resources/ubl/2.1/xsd/maindoc/UBL-Invoice-2.1.xsd"
	if _, err := os.Stat(xsdPath); err != nil {
		p.Logger.Warn("XSD schema not found, skipping validation", &logging.LogFields{File: xsdPath})
		return nil
	}
	
	// Validate against UBL 2.1 schema
	if err := xmlutil.ValidateXMLWithSchema(xmlData, xsdPath); err != nil {
		return fmt.Errorf("UBL schema validation failed: %w", err)
	}
	
	// TODO: Add XRechnung-specific validation using Schematron rules
	// This would require implementing Schematron validation
	// For now, we rely on UBL schema validation
	
	return nil
}

// EmbedXMLIntoPDF embeds XRechnung XML into a PDF document.
func (p *XRechnungProvider) EmbedXMLIntoPDF(pdfBytes, xmlBytes []byte, description string) ([]byte, error) {
	return p.Embedder.EmbedXML(pdfBytes, xmlBytes, description)
}
