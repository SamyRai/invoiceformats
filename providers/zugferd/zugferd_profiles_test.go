package zugferd

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"invoiceformats/pkg/models"
)

func TestZUGFeRDProfiles(t *testing.T) {
	tests := []struct {
		name     string
		profile  ZUGFeRDProfile
		expected ProfileRequirements
	}{
		{
			name:    "MINIMUM profile",
			profile: ProfileMinimum,
			expected: ProfileRequirements{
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
			},
		},
		{
			name:    "BASIC profile",
			profile: ProfileBasic,
			expected: ProfileRequirements{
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
			},
		},
		{
			name:    "EN16931 profile",
			profile: ProfileEN16931,
			expected: ProfileRequirements{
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
			},
		},
		{
			name:    "COMFORT profile",
			profile: ProfileComfort,
			expected: ProfileRequirements{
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
			},
		},
		{
			name:    "EXTENDED profile",
			profile: ProfileExtended,
			expected: ProfileRequirements{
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
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requirements := GetProfileRequirements(tt.profile)
			assert.Equal(t, tt.expected, requirements)
		})
	}
}

func TestZUGFeRDProfileBuilder_BasicProfile(t *testing.T) {
	// Create test invoice data for BASIC profile
	now := time.Now()
	invoice := models.InvoiceDetails{
		ID:       uuid.New(),
		Number:   "INV-001",
		Date:     now,
		Currency: models.Currency{Code: "EUR", Symbol: "€", Rate: decimal.NewFromInt(1)},
		Lines: []models.InvoiceLine{
			{
				ID:          uuid.New(),
				Description: "Test Item",
				Quantity:    decimal.NewFromInt(1),
				UnitPrice:   decimal.NewFromFloat(100.0),
				TaxRate:     decimal.NewFromFloat(19.0),
			},
		},
	}
	invoice.CalculateTotals()

	data := models.InvoiceData{
		Provider: models.CompanyInfo{
			ID:   uuid.New(),
			Name: "Test Supplier",
		},
		Client: models.ClientInfo{
			ID:   uuid.New(),
			Name: "Test Customer",
		},
		Invoice: invoice,
	}

	builder := NewZUGFeRDProfileBuilder(ProfileBasic)
	xmlBytes, err := builder.BuildXML(data)
	require.NoError(t, err)
	assert.NotEmpty(t, xmlBytes)
}

func TestZUGFeRDProfileBuilder_EN16931Profile(t *testing.T) {
	// Create test invoice data for EN16931 profile
	now := time.Now()
	invoice := models.InvoiceDetails{
		ID:       uuid.New(),
		Number:   "INV-001",
		Date:     now,
		DueDate:  now.AddDate(0, 0, 30),
		Currency: models.Currency{Code: "EUR", Symbol: "€", Rate: decimal.NewFromInt(1)},
		Lines: []models.InvoiceLine{
			{
				ID:          uuid.New(),
				Description: "Test Item",
				Quantity:    decimal.NewFromInt(1),
				UnitPrice:   decimal.NewFromFloat(100.0),
				TaxRate:     decimal.NewFromFloat(19.0),
				ProductCode: "ITEM-001",
			},
		},
	}
	invoice.CalculateTotals()

	data := models.InvoiceData{
		Provider: models.CompanyInfo{
			ID:   uuid.New(),
			Name: "Test Supplier",
			Address: models.Address{
				Street:     "Supplier Street 1",
				City:       "Supplier City",
				PostalCode: "12345",
				Country:    "DE",
			},
			Email:         "supplier@test.com",
			Phone:         "+49 123 456789",
			ContactPerson: "John Supplier",
			VATID:         "DE123456789",
			BankDetails: models.BankDetails{
				IBAN: "DE89370400440532013000",
				BIC:  "COBADEFFXXX",
			},
		},
		Client: models.ClientInfo{
			ID:   uuid.New(),
			Name: "Test Customer",
			Address: models.Address{
				Street:     "Customer Street 1",
				City:       "Customer City",
				PostalCode: "54321",
				Country:    "DE",
			},
			Email:         "customer@test.com",
			Phone:         "+49 987 654321",
			ContactPerson: "Jane Customer",
			VATID:         "DE987654321",
		},
		Invoice: invoice,
	}

	builder := NewZUGFeRDProfileBuilder(ProfileEN16931)
	xmlBytes, err := builder.BuildXML(data)
	require.NoError(t, err)
	assert.NotEmpty(t, xmlBytes)
}

func TestZUGFeRDProfileBuilder_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		profile     ZUGFeRDProfile
		data        models.InvoiceData
		expectedErr string
	}{
		{
			name:    "Missing supplier name",
			profile: ProfileBasic,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{Name: ""},
				Client:   models.ClientInfo{Name: "Test Customer"},
				Invoice:  models.InvoiceDetails{Number: "INV-001", Date: time.Now()},
			},
			expectedErr: "missing supplier name",
		},
		{
			name:    "Missing customer name",
			profile: ProfileBasic,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{Name: "Test Supplier"},
				Client:   models.ClientInfo{Name: ""},
				Invoice:  models.InvoiceDetails{Number: "INV-001", Date: time.Now()},
			},
			expectedErr: "missing customer name",
		},
		{
			name:    "Missing invoice number",
			profile: ProfileBasic,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{Name: "Test Supplier"},
				Client:   models.ClientInfo{Name: "Test Customer"},
				Invoice:  models.InvoiceDetails{Number: "", Date: time.Now()},
			},
			expectedErr: "missing invoice number",
		},
		{
			name:    "Missing supplier address for EN16931",
			profile: ProfileEN16931,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{
					Name:    "Test Supplier",
					Address: models.Address{Street: "", City: ""},
				},
				Client: models.ClientInfo{
					Name: "Test Customer",
					Address: models.Address{
						Street: "Customer Street",
						City:   "Customer City",
					},
				},
				Invoice: models.InvoiceDetails{Number: "INV-001", Date: time.Now(), Currency: models.Currency{Code: "EUR"}},
			},
			expectedErr: "supplier address required for EN16931 profile",
		},
		{
			name:    "Missing supplier contact for EN16931",
			profile: ProfileEN16931,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{
					Name:  "Test Supplier",
					Email: "",
					Phone: "",
					Address: models.Address{
						Street: "Test Street",
						City:   "Test City",
					},
				},
				Client: models.ClientInfo{
					Name: "Test Customer",
					Address: models.Address{
						Street: "Customer Street",
						City:   "Customer City",
					},
				},
				Invoice: models.InvoiceDetails{Number: "INV-001", Date: time.Now(), Currency: models.Currency{Code: "EUR"}},
			},
			expectedErr: "supplier contact information required for EN16931 profile",
		},
		{
			name:    "Missing supplier bank details for EN16931",
			profile: ProfileEN16931,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{
					Name:  "Test Supplier",
					Email: "test@supplier.com",
					Address: models.Address{
						Street: "Test Street",
						City:   "Test City",
					},
					BankDetails: models.BankDetails{IBAN: ""},
				},
				Client: models.ClientInfo{
					Name: "Test Customer",
					Address: models.Address{
						Street: "Customer Street",
						City:   "Customer City",
					},
				},
				Invoice: models.InvoiceDetails{Number: "INV-001", Date: time.Now(), Currency: models.Currency{Code: "EUR"}},
			},
			expectedErr: "supplier bank details required for EN16931 profile",
		},
		{
			name:    "Missing supplier VAT ID for EN16931",
			profile: ProfileEN16931,
			data: models.InvoiceData{
				Provider: models.CompanyInfo{
					Name:  "Test Supplier",
					Email: "test@supplier.com",
					Address: models.Address{
						Street: "Test Street",
						City:   "Test City",
					},
					BankDetails: models.BankDetails{IBAN: "DE89370400440532013000"},
					VATID:       "",
				},
				Client: models.ClientInfo{
					Name: "Test Customer",
					Address: models.Address{
						Street: "Customer Street",
						City:   "Customer City",
					},
				},
				Invoice: models.InvoiceDetails{Number: "INV-001", Date: time.Now(), Currency: models.Currency{Code: "EUR"}},
			},
			expectedErr: "supplier VAT ID required for EN16931 profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewZUGFeRDProfileBuilder(tt.profile)
			_, err := builder.BuildXML(tt.data)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestZUGFeRDProviderWithProfile(t *testing.T) {
	// Test creating providers with different profiles
	profiles := []ZUGFeRDProfile{
		ProfileBasic,
		ProfileEN16931,
		ProfileComfort,
		ProfileExtended,
	}

	for _, profile := range profiles {
		t.Run(string(profile), func(t *testing.T) {
			provider := NewZUGFeRDProviderWithProfile(nil, profile)
			assert.Equal(t, profile, provider.Builder.Profile)
		})
	}
}
