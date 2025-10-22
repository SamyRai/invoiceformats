# Usage

## CLI

```sh
# Generate invoice from YAML file
./invoicegen generate invoices/sample-invoice.yaml

# Generate sample invoice
./invoicegen generate --sample

# Generate with custom template and output
./invoicegen generate data.yaml --template modern-dark --output invoice.pdf

# Validate invoice data
./invoicegen validate data.yaml

# Dry run (validate without generating)
./invoicegen generate data.yaml --dry-run

# Generate with custom locale
./invoicegen generate data.yaml --locale de

# Generate XRechnung invoice (UBL 2.1 format)
./invoicegen generate data.yaml --format xrechnung

# Start HTTP API server
./invoicegen server --port 8080
```

## Library

Import Go interfaces from `pkg/` and `providers/` for custom integration.

## Available Templates

InvoiceFormats includes 8 modern HTML templates:

- **invoice.html.tmpl** - Default clean template
- **corporate-clean.html.tmpl** - Professional business style
- **classic-blue.html.tmpl** - Traditional blue theme
- **modern-dark.html.tmpl** - Dark mode design
- **creative-gradient.html.tmpl** - Colorful gradient theme
- **elegant-serif.html.tmpl** - Serif typography
- **minimalist_light.html.tmpl** - Minimal light design
- **playful-rounded.html.tmpl** - Rounded corners style

Use `--template` flag to specify a template:
```sh
./invoicegen generate data.yaml --template corporate-clean
```

## Supported Formats

InvoiceFormats supports multiple electronic invoice formats:

### ZUGFeRD
- **BASIC Profile**: Minimal requirements, basic invoice data
- **EN16931 Profile**: Full compliance with European standard EN 16931
- **COMFORT Profile**: Extended business information and features
- **EXTENDED Profile**: Maximum feature set with all possible fields
- Uses Cross Industry Invoice (CII) XML structure
- German standard for electronic invoices

### XRechnung
- **UBL 2.1 Format**: Fully implemented
- German public sector standard
- Uses Universal Business Language (UBL) XML structure
- Includes validation against UBL 2.1 schemas

### Usage Examples
```sh
# Generate ZUGFeRD invoice (default BASIC profile)
./invoicegen generate data.yaml

# Generate ZUGFeRD EN16931 profile
./invoicegen generate data.yaml --profile en16931

# Generate ZUGFeRD COMFORT profile
./invoicegen generate data.yaml --profile comfort

# Generate ZUGFeRD EXTENDED profile
./invoicegen generate data.yaml --profile extended

# Generate XRechnung invoice
./invoicegen generate data.yaml --format xrechnung

# Validate XRechnung XML
./invoicegen validate data.yaml --format xrechnung
```

## HTTP API Server

InvoiceFormats includes a REST API server for programmatic access:

### Starting the Server
```sh
# Start on default port 8080
./invoicegen server

# Start on custom port
./invoicegen server --port 9090

# Start on specific host
./invoicegen server --host 0.0.0.0 --port 8080
```

### API Endpoints

#### Health Check
```sh
GET /health
```

#### Generate Invoice
```sh
POST /api/v1/generate
Content-Type: application/json

{
  "data": {
    "provider": {"name": "Your Company"},
    "client": {"name": "Customer Name"},
    "invoice": {
      "number": "INV-001",
      "date": "2025-01-01",
      "currency": {"code": "EUR"},
      "lines": [
        {
          "description": "Service",
          "quantity": 1,
          "unit_price": 100.00,
          "tax_rate": 19.0
        }
      ]
    }
  },
  "output_file": "invoice.pdf",
  "template": "modern",
  "locale": "en"
}
```

#### Validate Invoice
```sh
POST /api/v1/validate
Content-Type: application/json

{
  "data": { /* invoice data */ }
}
```

#### List Templates
```sh
GET /api/v1/templates
```

#### List Locales
```sh
GET /api/v1/locales
```

## Sample Data

See `invoices/` for YAML invoice examples.

## Markdown Support

InvoiceFormats supports **safe Markdown formatting** for rich text content in invoices. This allows you to use formatting like **bold**, *italic*, lists, and more while maintaining security and consistency.

### Supported Features

- **Bold text**: `**text**` or `__text__`
- *Italic text*: `*text*` or `_text_`
- ~~Strikethrough~~: `~~text~~` (for corrections)
- Lists: `- item` and `1. item`
- Task lists: `- [ ] task` and `- [x] completed`
- Headers: `## Heading` (for terms and conditions)
- Line breaks: Use actual line breaks in YAML (no more `\n\n`)

### Usage Examples

#### Line Item Descriptions
```yaml
lines:
  - description: |
      **Buchhaltungssystem-Entwicklung, Phase 1**

      *gemäß Vertrag vom 01.09.2025, Etappen 0–6 (Restvergütung)*

      - Migration/Architektur-Update
      - Patterns & Parser
      - Bank-Statement UI/Export
```

#### Notes and Signatures
```yaml
notes: |
  **Zahlungsbedingungen:**
  - Zahlung innerhalb von 30 Tagen
  - *Kleinunternehmerregelung (§19 UStG)*
  
  **Mit freundlichen Grüßen**  
  Damir Mukimov
```

#### Terms and Conditions
```yaml
terms: |
  ## Allgemeine Geschäftsbedingungen
  
  ### Zahlungsbedingungen
  - Zahlung innerhalb von 30 Tagen
  - Bei Verzug: 5% p.a. Verzugszinsen
  
  ### Haftungsausschluss
  *Die Haftung ist auf den Vertragswert begrenzt.*
```

### Migration from `\n\n`

#### Before (Old Way)
```yaml
description: "Service description\n\nContract reference"
```

#### After (New Way)
```yaml
description: |
  **Service description**

  *Contract reference*
```

### Best Practices

1. **Use real line breaks** in YAML instead of `\n\n`
2. **Keep formatting simple** - invoices should be professional
3. **Use bold for emphasis** - service names, important terms
4. **Use italic for references** - contract dates, legal references
5. **Use lists for features** - service deliverables, payment terms
6. **Test across templates** - ensure consistent rendering

### Security Features

- **Safe parser**: Uses `goldmark` with limited extensions
- **No HTML injection**: Controlled markdown subset only
- **Error handling**: Falls back to escaped text if parsing fails
- **No external links**: Links are not supported for security

### Template Support

All templates support Markdown consistently:
- ✅ **invoice.html.tmpl** (main template)
- ✅ **corporate-clean.html.tmpl**
- ✅ **classic-blue.html.tmpl**
- ✅ **modern-dark.html.tmpl**
- ✅ **creative-gradient.html.tmpl**
- ✅ **elegant-serif.html.tmpl**
- ✅ **minimalist_light.html.tmpl**
- ✅ **playful-rounded.html.tmpl**
