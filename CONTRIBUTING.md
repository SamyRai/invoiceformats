# Contributing to InvoiceFormats

Thank you for your interest in contributing to InvoiceFormats! This document provides guidelines for contributing to the project.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/your-username/invoiceformats.git`
3. Create a feature branch: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `go test ./...`
6. Commit your changes: `git commit -m "Add your feature"`
7. Push to your fork: `git push origin feature/your-feature-name`
8. Create a Pull Request

## Development Guidelines

### Code Style

- Follow Go standard formatting (`gofmt`)
- Use meaningful variable and function names
- Add comments for public functions and complex logic
- Keep functions small and focused (single responsibility)

### Testing

- Write tests for all new functionality
- Maintain or improve test coverage
- Use table-driven tests where appropriate
- Test error cases and edge conditions

### Documentation

- Update relevant documentation for new features
- Add examples for new functionality
- Update README.md if needed
- Follow existing documentation style

## Project Structure

- **cmd/**: CLI entrypoints
- **internal/**: Internal utilities and configuration
- **pkg/**: Public packages and interfaces
- **providers/**: Format-specific implementations
- **docs/**: Documentation files
- **invoices/**: Sample data and templates

## Areas for Contribution

### High Priority
- Complete XRechnung implementation
- Add ZUGFeRD EN16931, COMFORT, and EXTENDED profiles
- Improve error handling and logging
- Add HTTP API server mode

### Medium Priority
- Add more invoice templates
- Enhance i18n support
- Improve documentation
- Add more sample invoices

### Low Priority
- Performance optimizations
- Additional validation rules
- Integration examples

## TODO Management

- Update TODOs with context, priority, and effort estimates
- Use format: `TODO [context=description, priority=high/medium/low, effort=Xh]: Description`
- Remove completed TODOs
- Add new TODOs for discovered issues

## Pull Request Process

1. Ensure all tests pass
2. Update documentation if needed
3. Add tests for new functionality
4. Follow the existing code style
5. Provide a clear description of changes
6. Reference any related issues

## Questions?

Feel free to open an issue for questions or discussions about contributions.