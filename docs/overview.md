# Overview

InvoiceFormats is a Go library and CLI for generating, validating, and embedding electronic invoices in compliance with European standards (ZUGFeRD, XRechnung, EN16931, UBL). It is designed for extensibility, testability, and production use.

## Key Features

- PDF invoice generation with embedded XML
- EN16931 and UBL validation
- 8 modern HTML templates with i18n (17+ languages)
- Markdown formatting support for rich text
- CLI and library support
- Docker-ready
- ZUGFeRD BASIC profile implementation
- XRechnung UBL 2.1 support (implemented)

## Supported Formats

- **ZUGFeRD**: BASIC, EN16931, COMFORT, EXTENDED profiles (all implemented)
- **XRechnung**: UBL 2.1 format (implemented with validation)
- **EN16931**: Validation support
- **UBL**: XRechnung uses UBL 2.1, ZUGFeRD uses CII format

See [architecture.md](architecture.md) for design details.
