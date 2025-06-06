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
			OrderID:       "ORD-KMH-202506",
			PaymentLinkID: "INV-KMH-202506",
			URL:           "https://app.midtrans.com/payment-links/INV-KMH-202506",
		},
		"bulanan": {
			OrderID:       "ORD-KMH-202505",
			PaymentLinkID: "INV-KMH-202505",
			URL:           "https://app.midtrans.com/payment-links/INV-KMH-202505",
		},
	},
	"laki_laki": {
		"harian": {
			OrderID:       "ORD-KMH-202502",
			PaymentLinkID: "INV-KMH-202502",
			URL:           "https://app.midtrans.com/payment-links/INV-KMH-202502",
		},
		"bulanan": {
			OrderID:       "ORD-KMH-202503",
			PaymentLinkID: "INV-KMH-202503",
			URL:           "https://app.midtrans.com/payment-links/INV-KMH-202503",
		},
	},
	"VIP": {
		"harian": {
			OrderID:       "ORD-KMNH-202502",
			PaymentLinkID: "INV-KMNH-202502",
			URL:           "https://app.midtrans.com/payment-links/INV-KMNH-202502",
		},
		"bulanan": {
			OrderID:       "ORD-KMNH-202501",
			PaymentLinkID: "INV-KMNH-202501",
			URL:           "https://app.midtrans.com/payment-links/INV-KMNH-202501",
		},
	},
	"ruang_rapat": {
		"harian": {
			OrderID:       "ORD-RR-20250715",
			PaymentLinkID: "INV-RR-20250715",
			URL:           "https://app.midtrans.com/payment-links/INV-RR-20250715",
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
