# Architecture

## Directory Structure

- **cmd/**: CLI entrypoints (generate, validate commands)
- **internal/**: config, schema, xmlgen utilities
- **pkg/**: core logic (models, pdf, render, validation, logging, i18n)
- **providers/**: format-specific logic (ZUGFeRD, XRechnung)
- **invoices/**: sample invoice data and templates
- **external/**: schemas, XSLT, and resources

## Design Principles

Follows SOLID, single responsibility, and clean architecture principles. Interfaces are defined in `pkg/interfaces/`.

## Key Components

- **Models**: Invoice data structures and business logic
- **Render**: Template engine with Markdown support and i18n
- **PDF**: PDF generation and XML embedding
- **Validation**: Data validation and schema checking
- **Providers**: Format-specific implementations
  - **ZUGFeRD**: CII format (BASIC profile implemented)
  - **XRechnung**: UBL 2.1 format (fully implemented)

## Template System

- 8 HTML templates with Tailwind CSS
- Markdown formatting support for rich text
- Internationalization with 17+ languages
- Customizable themes and styling

See code comments and TODOs for further details.
