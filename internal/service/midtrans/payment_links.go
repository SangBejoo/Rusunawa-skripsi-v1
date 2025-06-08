package midtrans

// PaymentLink stores information about a pre-generated Midtrans payment link
type PaymentLink struct {
	OrderID       string
	PaymentLinkID string
	URL           string
}

// PaymentLinkCatalog maps room classifications and rental types to pre-generated payment links
var PaymentLinkCatalog = map[string]map[string]PaymentLink{
	"perempuan": {
		"harian": {
			OrderID:       "ORD-HRS-2",
			PaymentLinkID: "INV-HRS-2",
			URL:           "https://app.midtrans.com/payment-links/INV-HRS-2",
		},
		"bulanan": {
			OrderID:       "ORD-BLS-2",
			PaymentLinkID: "INV-BLS-2",
			URL:           "https://app.midtrans.com/payment-links/INV-BLS-2",
		},
	},
	"laki_laki": {
		"harian": {
			OrderID:       "ORD-HRS-1",
			PaymentLinkID: "INV-HRS-1",
			URL:           "https://app.midtrans.com/payment-links/INV-HRS-1",
		},
		"bulanan": {
			OrderID:       "ORD-BLS-1",
			PaymentLinkID: "INV-BLS-1",
			URL:           "https://app.midtrans.com/payment-links/INV-BLS-1",
		},
	},
	"VIP": {
		"harian": {
			OrderID:       "ORD-HRU-1",
			PaymentLinkID: "INV-HRU-1",
			URL:           "https://app.midtrans.com/payment-links/INV-HRU-1",
		},
		"bulanan": {
			OrderID:       "ORD-BLU-1",
			PaymentLinkID: "INV-BLU-1",
			URL:           "https://app.midtrans.com/payment-links/INV-BLU-1",
		},
	},
	"ruang_rapat": {
		"harian": {
			OrderID:       "ORD-HRR-1",
			PaymentLinkID: "INV-HRR-1",
			URL:           "https://app.midtrans.com/payment-links/INV-HRR-1",
		},
	},
}

// GetPaymentLink returns the appropriate payment link based on room classification and rental type
func GetPaymentLink(classification, rentalType string) (*PaymentLink, bool) {
	if classLinks, ok := PaymentLinkCatalog[classification]; ok {
		if link, ok := classLinks[rentalType]; ok {
			return &link, true
		}
	}
	return nil, false
}
