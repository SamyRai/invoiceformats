# InvoiceFormats

A modern, production-ready Go library and CLI for generating, validating, and embedding compliant electronic invoices (PDF, XML) in formats such as ZUGFeRD and XRechnung.

---

## Index

- [Overview](#overview)
- [Features](#features)
- [Supported Formats](#supported-formats)
- [Getting Started](#getting-started)
- [Usage](#usage)
- [Configuration](#configuration)
- [Architecture](#architecture)
- [Testing](#testing)
- [Contributing](#contributing)
- [License](#license)
- [Roadmap](#roadmap)
- [Changelog](#changelog)

---

## Overview

InvoiceFormats provides a robust, extensible platform for generating, validating, and embedding electronic invoices in compliance with European standards.

## Features

- Generate PDF invoices with embedded XML (ZUGFeRD, XRechnung)
- Validate invoices against EN16931 and UBL schemas
- 8 modern HTML templates with customizable themes
- Internationalization support (17+ languages)
- Markdown formatting support for rich text content
- Dependency injection and interface-driven design
- Comprehensive error handling and logging
- CLI and library modes
- Docker containerization support

## Supported Formats

- **ZUGFeRD** (BASIC, EN16931, COMFORT, EXTENDED profiles implemented)
- **XRechnung** (UBL 2.1 format implemented with validation)
- **EN16931** (validation support)
- **UBL** (XRechnung uses UBL 2.1, ZUGFeRD uses CII)

## Getting Started

### Prerequisites

- Go 1.21+ (tested with Go 1.21, 1.22, 1.23)
- [pdfcpu](https://pdfcpu.io/) (for PDF/A-3 embedding)

### Installation

```sh
git clone https://github.com/your-org/invoiceformats.git
cd invoiceformats
go mod tidy
```

### Build CLI

```sh
go build -o invoicegen ./cmd/invoicegen
```

## Usage

### CLI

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

# Start HTTP API server
./invoicegen server --port 8080
```

### Library

Import and use Go interfaces from `pkg/` and `providers/` for custom integration.

## Configuration

- See `internal/config/config.go` for YAML/ENV config structure
- Example config options: default currency, due days, PDF settings, template theme, etc.
- Markdown formatting support for rich text content in invoices
- 17+ language locales available in `pkg/render/locales/`

## Architecture

- **cmd/**: CLI entrypoints
- **internal/**: config, schema, xmlgen utilities
- **pkg/**: core logic (models, pdf, render, validation, logging, i18n)
- **providers/**: format-specific logic (ZUGFeRD, XRechnung)
- **invoices/**: sample invoice data
- **external/**: schemas, XSLT, and resources

Follows SOLID, single responsibility, and clean architecture principles. Interfaces are defined in `pkg/interfaces/`.

## Testing

- Run all tests: `go test ./...`
- Unit tests cover all major logic, including edge cases and error handling.
- See `providers/zugferd/builder_test.go`, `pkg/render/render_test.go`, etc.

## Contributing

- Follow code style, add tests, and update TODOs as needed
- All contributions must include tests and documentation
- See [docs/contributing.md](docs/contributing.md) for detailed guidelines

## License

Specify your license in a `LICENSE` file (MIT, Apache 2.0, etc.)

## Roadmap

- [x] Complete XRechnung implementation ✅
- [x] Add HTTP API server mode ✅
- [x] Add ZUGFeRD EN16931, COMFORT, and EXTENDED profiles ✅
- [ ] Add Schematron validation for XRechnung
- [ ] Improve error domain and logging
- [ ] Add more sample invoices and docs

## Changelog

See `CHANGELOG.md` (to be created)

---

For more details, see code comments, TODOs, and the `pkg/` and `providers/` directories.
