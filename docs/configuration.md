# Configuration

Configuration is managed via YAML files and environment variables.

## Example Options

- Default currency (EUR, USD, etc.)
- Default due days (30 days)
- PDF settings (DPI, page size, margins)
- Template theme selection
- Logging configuration
- Server settings (for API mode)

## Text Formatting

InvoiceFormats supports Markdown formatting in YAML fields for rich text content:

- **Line item descriptions** - Use Markdown for service details
- **Notes and signatures** - Format legal text and signatures
- **Terms and conditions** - Structure legal documents

See [Usage](usage.md#markdown-support) for detailed Markdown formatting guide.

## Configuration Files

See `internal/config/config.go` for all options and validation tags.

## Available Locales

InvoiceFormats supports 17+ languages:

- **ar** - Arabic
- **de** - German  
- **en** - English
- **es** - Spanish
- **fr** - French
- **it** - Italian
- **ja** - Japanese
- **ko** - Korean
- **nl** - Dutch
- **pl** - Polish
- **pt** - Portuguese
- **ru** - Russian
- **tr** - Turkish
- **tt** - Tatar
- **uk** - Ukrainian
- **zh** - Chinese
- **hi** - Hindi

Use `--locale` flag to specify a language:
```sh
./invoicegen generate data.yaml --locale de
```
