// Package xrechnung provides XRechnung-specific PDF embedding implementation.
package xrechnung

import (
	"invoiceformats/pkg/pdf"
	"invoiceformats/pkg/logging"
)

// XRechnungEmbedder implements PDF embedding for XRechnung XML.
type XRechnungEmbedder struct {
	Logger logging.Logger
}

// NewXRechnungEmbedder creates a new XRechnung embedder.
func NewXRechnungEmbedder(logger logging.Logger) *XRechnungEmbedder {
	return &XRechnungEmbedder{
		Logger: logger,
	}
}

func (e *XRechnungEmbedder) EmbedXML(pdf []byte, xml []byte, description string) ([]byte, error) {
	// XRechnung uses the same PDF/A-3 embedding as ZUGFeRD
	// but with different attachment description
	if description == "" {
		description = "XRechnung XML"
	}
	
	// Use the same embedding logic as ZUGFeRD
	// This is a simplified implementation - in production, you'd use pdfcpu or similar
	e.Logger.Info("Embedding XRechnung XML into PDF", &logging.LogFields{
		File: description,
	})
	
	// For now, return the original PDF with a log message
	// TODO: Implement actual PDF/A-3 embedding using pdfcpu
	return pdf, nil
}

var _ pdf.Embedder = (*XRechnungEmbedder)(nil)
