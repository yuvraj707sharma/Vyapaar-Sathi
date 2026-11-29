package data

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"vyaparvoice/models"
)

// Store holds thread-safe in-memory state seeded with authentic Indian MSME data.
type Store struct {
	mu             sync.RWMutex
	merchant       models.MerchantProfile
	parties        []models.Party
	inventory      []models.Product
	rateHistory    []models.RateHistoryEntry
	invoices       []models.Invoice
	activities     []models.ActivityLog
	recoveredToday float64
	parchisCount   int
	invoiceSeq     int
	challanSeq     int
}

// NewStore creates a Store initialized from environment defaults and seed data.
func NewStore() *Store {
	s := &Store{}
	s.Reset()
	return s
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// Reset restores the demo seed dataset cleanly.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.merchant = models.MerchantProfile{
		Name:       envOrDefault("MERCHANT_NAME", "Khandelwal Kirana & Traders"),
		HindiName:  "खंडेलवाल किराना एंड ट्रेडर्स",
		GSTIN:      envOrDefault("MERCHANT_GSTIN", "08AABCK4921M1Z7"),
		UPIID:      envOrDefault("MERCHANT_UPI_ID", "khandelwaltraders@okicici"),
		Phone:      envOrDefault("MERCHANT_PHONE", "919829012345"),
		Address:    "Shop 14, Vishwakarma Mandi Yard, Sikar Road, Jaipur - 302013",
		State:      envOrDefault("MERCHANT_STATE", "Rajasthan"),
		StateCode:  envOrDefault("MERCHANT_STATE_CODE", "08"),
		City:       "Jaipur",
		BankName:   "ICICI Bank Current A/c",
		AccountRef: "XXXX-4821",
	}

	s.parties = []models.Party{
		{
			ID:            "party-ramesh",
			Name:          "Ramesh Traders",
			DisplayAlias:  "Ramesh Traders (Jaipur)",
			Aliases:       []string{"ramesh traders", "ramesh", "ramesh ji", "ramesh trading"},
			Phone:         "919829144510",
			GSTIN:         "08AABCR4412N1Z5",
			State:         "Rajasthan",
			StateCode:     "08",
			City:          "Jaipur",
			CreditLimit:   250000,
			Outstanding:   18500,
			OverdueDays:   6,
			LastBillNo:    "VV-2026-1038",
			LastBillDate:  "21 Nov 2026",
			Relationship:  "Wholesale Partner · 6 yrs",
			PreferredLang: "Hinglish",
		},
		{
			ID:            "party-sharma",
			Name:          "Sharma Kirana & General Store",
			DisplayAlias:  "Sharma ji (Ajmer)",
			Aliases:       []string{"sharma ji", "sharma", "sharma kirana", "sharma store", "sharmaji"},
			Phone:         "919828077123",
			GSTIN:         "08AADCS8821P1Z2",
			State:         "Rajasthan",
			StateCode:     "08",
			City:          "Ajmer",
			CreditLimit:   125000,
			Outstanding:   35000,
			OverdueDays:   22,
			LastBillNo:    "VV-2026-1042",
			LastBillDate:  "07 Nov 2026",
			Relationship:  "Trusted Retailer · 4 yrs",
			PreferredLang: "Hinglish",
		},
		{
			ID:            "party-verma",
			Name:          "Verma Hardware & Paints",
			DisplayAlias:  "Verma ji (Kota)",
			Aliases:       []string{"verma ji", "verma", "verma hardware", "verma paints", "vermaji"},
			Phone:         "919414166209",
			GSTIN:         "08AABCV1904K1Z9",
			State:         "Rajasthan",
			StateCode:     "08",
			City:          "Kota",
			CreditLimit:   200000,
			Outstanding:   12400,
			OverdueDays:   11,
			LastBillNo:    "VV-2026-0988",
			LastBillDate:  "14 Nov 2026",
			Relationship:  "Paint & Hardware Dealer · 5 yrs",
			PreferredLang: "Hinglish",
		},
		{
			ID:            "party-agarwal",
			Name:          "Agarwal Supermart",
			DisplayAlias:  "Agarwal Supermart (Delhi)",
			Aliases:       []string{"agarwal", "agarwal supermart", "aggarwal", "agarwal ji"},
			Phone:         "919811233490",
			GSTIN:         "07AABCA7721E1Z4",
			State:         "Delhi",
			StateCode:     "07",
			City:          "New Delhi",
			CreditLimit:   350000,
			Outstanding:   64000,
			OverdueDays:   38,
			LastBillNo:    "VV-2026-0961",
			LastBillDate:  "22 Oct 2026",
			Relationship:  "Inter-State Supermart · 3 yrs",
			PreferredLang: "English/Hinglish",
		},
		{
			ID:            "party-patel",
			Name:          "Patel Agro & Distributors",
			DisplayAlias:  "Patel Agro (Ahmedabad)",
			Aliases:       []string{"patel", "patel agro", "patel ji", "patel distributors"},
			Phone:         "919825099104",
			GSTIN:         "24AABCP3309L1Z1",
			State:         "Gujarat",
			StateCode:     "24",
			City:          "Ahmedabad",
			CreditLimit:   400000,
			Outstanding:   0,
			OverdueDays:   0,
			LastBillNo:    "VV-2026-1019",
			LastBillDate:  "18 Nov 2026",
			Relationship:  "Bulk Distributor · 2 yrs",
			PreferredLang: "English/Hinglish",
		},
		{
			ID:            "party-gupta",
			Name:          "Gupta Provision Store",
			DisplayAlias:  "Gupta Store (Jaipur)",
			Aliases:       []string{"gupta", "gupta ji", "gupta provision", "gupta store"},
			Phone:         "919782155102",
			GSTIN:         "UNREGISTERED",
			State:         "Rajasthan",
			StateCode:     "08",
			City:          "Jaipur",
			CreditLimit:   50000,
			Outstanding:   9250,
			OverdueDays:   9,
			LastBillNo:    "VV-2026-1031",
			LastBillDate:  "20 Nov 2026",
			Relationship:  "Neighborhood Kirana · 7 yrs",
			PreferredLang: "Hindi",
		},
	}

	s.inventory = []models.Product{
		{
			ID:           "prod-fortune-oil",
			SKU:          "OIL-FRT-15L",
			Name:         "Fortune Refined Soyabean Oil (15L)",
			HindiName:    "फॉर्च्यून रिफाइंड तेल (15 लीटर)",
			Aliases:      []string{"fortune oil", "fortune", "soyabean oil", "refined oil", "oil", "tel"},
			Category:     "Edible Oils",
			HSNCode:      "1512",
			GSTSlab:      5,
			Unit:         "Carton",
			UnitShort:    "ctn",
			GodownRack:   "Bay A-04 (Edible Oils)",
			StockQty:     142,
			ReorderLevel: 30,
			StandardRate: 2180,
			MRP:          2450,
			BatchNo:      "FO-2611A",
		},
		{
			ID:           "prod-basmati-rice",
			SKU:          "RICE-BAS-25K",
			Name:         "Basmati Rice Premium Rozana (25kg)",
			HindiName:    "बासमती चावल प्रीमियम (25 किलो)",
			Aliases:      []string{"basmati rice", "basmati", "rice", "chawal", "rozana rice"},
			Category:     "Grains & Staples",
			HSNCode:      "1006",
			GSTSlab:      5,
			Unit:         "Bori",
			UnitShort:    "bori",
			GodownRack:   "Bay B-02 (Grain Section)",
			StockQty:     68,
			ReorderLevel: 20,
			StandardRate: 2450,
			MRP:          2800,
			BatchNo:      "BR-2610C",
		},
		{
			ID:           "prod-asian-paints-20l",
			SKU:          "PNT-APU-20L",
			Name:         "Asian Paints Apex Ultima (20 Litre)",
			HindiName:    "एशियन पेंट्स एपेक्स अल्टिमा (20 लीटर)",
			Aliases:      []string{"asian paints 20 litre", "asian paints 20l", "asian paints", "asian paint", "apex ultima", "paint", "20 litre paint"},
			Category:     "Paints & Hardware",
			HSNCode:      "3209",
			GSTSlab:      18,
			Unit:         "Bucket (20L)",
			UnitShort:    "bucket",
			GodownRack:   "Rack C-11 (Hardware & Paints)",
			StockQty:     24,
			ReorderLevel: 15,
			StandardRate: 4650,
			MRP:          5490,
			BatchNo:      "AP-8842W",
		},
		{
			ID:           "prod-aashirvaad-atta",
			SKU:          "ATT-ASH-50K",
			Name:         "Aashirvaad Shudh Chakki Atta (5x10kg)",
			HindiName:    "आशीर्वाद शुद्ध चक्की आटा (50 किलो)",
			Aliases:      []string{"aashirvaad atta", "aashirvaad", "atta", "wheat flour", "flour"},
			Category:     "Grains & Staples",
			HSNCode:      "1101",
			GSTSlab:      5,
			Unit:         "Bundle",
			UnitShort:    "bundle",
			GodownRack:   "Bay B-01 (Grain Section)",
			StockQty:     54,
			ReorderLevel: 15,
			StandardRate: 2050,
			MRP:          2325,
			BatchNo:      "AA-2611F",
		},
		{
			ID:           "prod-amul-ghee",
			SKU:          "GHE-AML-12L",
			Name:         "Amul Pure Cow Ghee (12x1L Case)",
			HindiName:    "अमूल शुद्ध घी (12 लीटर केस)",
			Aliases:      []string{"amul ghee", "pure ghee", "ghee", "amul"},
			Category:     "Dairy",
			HSNCode:      "0405",
			GSTSlab:      12,
			Unit:         "Carton",
			UnitShort:    "ctn",
			GodownRack:   "Bay A-01 (Dairy Bay)",
			StockQty:     11,
			ReorderLevel: 12,
			StandardRate: 7080,
			MRP:          7800,
			BatchNo:      "AG-1109D",
		},
		{
			ID:           "prod-tata-salt",
			SKU:          "SLT-TAT-50K",
			Name:         "Tata Iodized Salt (50x1kg Sack)",
			HindiName:    "टाटा नमक (50 किलो बोरी)",
			Aliases:      []string{"tata salt", "salt", "namak", "tata namak"},
			Category:     "Staples",
			HSNCode:      "2501",
			GSTSlab:      0,
			Unit:         "Bori",
			UnitShort:    "bori",
			GodownRack:   "Bay B-07 (Staples)",
			StockQty:     95,
			ReorderLevel: 25,
			StandardRate: 1120,
			MRP:          1400,
			BatchNo:      "TS-2609K",
		},
		{
			ID:           "prod-surf-excel",
			SKU:          "DET-SRF-24K",
			Name:         "Surf Excel Easy Wash (24kg Carton)",
			HindiName:    "सर्फ एक्सेल ईज़ी वॉश (24 किलो)",
			Aliases:      []string{"surf excel", "surf", "detergent", "washing powder"},
			Category:     "FMCG Home Care",
			HSNCode:      "3402",
			GSTSlab:      18,
			Unit:         "Carton",
			UnitShort:    "ctn",
			GodownRack:   "Rack D-03 (FMCG)",
			StockQty:     47,
			ReorderLevel: 15,
			StandardRate: 2940,
			MRP:          3360,
			BatchNo:      "SE-2611M",
		},
		{
			ID:           "prod-ultratech-cement",
			SKU:          "CEM-ULT-50K",
			Name:         "UltraTech Weather Plus Cement (50kg)",
			HindiName:    "अल्ट्राटेक सीमेंट (50 किलो बैग)",
			Aliases:      []string{"ultratech cement", "ultratech", "cement"},
			Category:     "Building Materials",
			HSNCode:      "2523",
			GSTSlab:      28,
			Unit:         "Bag",
			UnitShort:    "bag",
			GodownRack:   "Yard Y-02 (Bulk Shed)",
			StockQty:     310,
			ReorderLevel: 100,
			StandardRate: 385,
			MRP:          430,
			BatchNo:      "UC-2611B",
		},
		{
			ID:           "prod-haldiram-bhujia",
			SKU:          "SNK-HAL-20P",
			Name:         "Haldiram Bhujia Sev (20x400g Carton)",
			HindiName:    "हल्दीराम भुजिया सेव (20 पैक कार्टन)",
			Aliases:      []string{"haldiram bhujia", "bhujia", "haldiram", "namkeen"},
			Category:     "Packaged Snacks",
			HSNCode:      "2106",
			GSTSlab:      12,
			Unit:         "Carton",
			UnitShort:    "ctn",
			GodownRack:   "Rack D-05 (FMCG)",
			StockQty:     62,
			ReorderLevel: 20,
			StandardRate: 1640,
			MRP:          1900,
			BatchNo:      "HB-2611N",
		},
		{
			ID:           "prod-parle-g",
			SKU:          "BIS-PRL-48P",
			Name:         "Parle-G Gold Biscuits (48 Pack Carton)",
			HindiName:    "पारले-जी गोल्ड बिस्कुट (48 पैक)",
			Aliases:      []string{"parle g", "parle-g", "parle", "biscuit", "biscuits"},
			Category:     "Packaged Snacks",
			HSNCode:      "1905",
			GSTSlab:      18,
			Unit:         "Carton",
			UnitShort:    "ctn",
			GodownRack:   "Rack D-01 (FMCG)",
			StockQty:     110,
			ReorderLevel: 25,
			StandardRate: 840,
			MRP:          960,
			BatchNo:      "PG-2611P",
		},
	}

	s.rateHistory = []models.RateHistoryEntry{
		{
			ID:        "rh-1",
			PartyID:   "party-verma",
			PartyName: "Verma Hardware & Paints",
			ProductID: "prod-asian-paints-20l",
			InvoiceNo: "VV-2026-0988",
			Date:      "14 Nov 2026",
			Quantity:  8,
			Unit:      "Bucket (20L)",
			Rate:      4420,
			GSTSlab:   18,
			Note:      "Regular contractor rate (-₹230 vs standard ₹4,650)",
		},
		{
			ID:        "rh-2",
			PartyID:   "party-verma",
			PartyName: "Verma Hardware & Paints",
			ProductID: "prod-asian-paints-20l",
			InvoiceNo: "VV-2026-0912",
			Date:      "28 Oct 2026",
			Quantity:  12,
			Unit:      "Bucket (20L)",
			Rate:      4480,
			GSTSlab:   18,
			Note:      "Diwali pre-season booking rate",
		},
		{
			ID:        "rh-3",
			PartyID:   "party-verma",
			PartyName: "Verma Hardware & Paints",
			ProductID: "prod-asian-paints-20l",
			InvoiceNo: "VV-2026-0840",
			Date:      "05 Oct 2026",
			Quantity:  6,
			Unit:      "Bucket (20L)",
			Rate:      4500,
			GSTSlab:   18,
			Note:      "Standard partner tier",
		},
		{
			ID:        "rh-4",
			PartyID:   "party-ramesh",
			PartyName: "Ramesh Traders",
			ProductID: "prod-fortune-oil",
			InvoiceNo: "VV-2026-1038",
			Date:      "21 Nov 2026",
			Quantity:  20,
			Unit:      "Carton",
			Rate:      2150,
			GSTSlab:   5,
			Note:      "Mandi wholesale volume rate",
		},
		{
			ID:        "rh-5",
			PartyID:   "party-ramesh",
			PartyName: "Ramesh Traders",
			ProductID: "prod-basmati-rice",
			InvoiceNo: "VV-2026-1038",
			Date:      "21 Nov 2026",
			Quantity:  15,
			Unit:      "Bori",
			Rate:      2400,
			GSTSlab:   5,
			Note:      "Bulk rice slab",
		},
		{
			ID:        "rh-6",
			PartyID:   "party-sharma",
			PartyName: "Sharma Kirana & General Store",
			ProductID: "prod-aashirvaad-atta",
			InvoiceNo: "VV-2026-1042",
			Date:      "07 Nov 2026",
			Quantity:  10,
			Unit:      "Bundle",
			Rate:      2020,
			GSTSlab:   5,
			Note:      "Credit 15 days",
		},
		{
			ID:        "rh-7",
			PartyID:   "party-agarwal",
			PartyName: "Agarwal Supermart",
			ProductID: "prod-surf-excel",
			InvoiceNo: "VV-2026-0961",
			Date:      "22 Oct 2026",
			Quantity:  18,
			Unit:      "Carton",
			Rate:      2890,
			GSTSlab:   18,
			Note:      "IGST inter-state Delhi supply",
		},
	}

	s.invoices = []models.Invoice{
		{
			ID:          "inv-seed-1042",
			InvoiceNo:   "VV-2026-1042",
			InvoiceDate: "07 Nov 2026",
			DueDate:     "22 Nov 2026",
			PartyID:     "party-sharma",
			PartyName:   "Sharma Kirana & General Store",
			PartyGSTIN:  "08AADCS8821P1Z2",
			PartyPhone:  "919828077123",
			PartyState:  "Rajasthan",
			SupplyType:  "INTRA_STATE",
			SubTotal:    33333.33,
			TotalCGST:   833.34,
			TotalSGST:   833.33,
			TotalTax:    1666.67,
			GrandTotal:  35000,
			WithChallan: false,
			Status:      "OVERDUE",
			Items: []models.InvoiceItem{
				{
					ProductID:    "prod-aashirvaad-atta",
					Name:         "Aashirvaad Shudh Chakki Atta (5x10kg)",
					HSNCode:      "1101",
					Quantity:     10,
					Unit:         "Bundle",
					Rate:         2020,
					TaxableValue: 20200,
					GSTRate:      5,
					CGSTAmount:   505,
					SGSTAmount:   505,
					TotalAmount:  21210,
				},
				{
					ProductID:    "prod-amul-ghee",
					Name:         "Amul Pure Cow Ghee (12x1L Case)",
					HSNCode:      "0405",
					Quantity:     2,
					Unit:         "Carton",
					Rate:         6156.25,
					TaxableValue: 12312.50,
					GSTRate:      12,
					CGSTAmount:   738.75,
					SGSTAmount:   738.75,
					TotalAmount:  13790,
				},
			},
			VoiceSourceSummary: "Seeded pending udhari invoice",
			CreatedAt:          "2026-11-07T11:15:00+05:30",
		},
		{
			ID:          "inv-seed-1038",
			InvoiceNo:   "VV-2026-1038",
			InvoiceDate: "21 Nov 2026",
			DueDate:     "06 Dec 2026",
			PartyID:     "party-ramesh",
			PartyName:   "Ramesh Traders",
			PartyGSTIN:  "08AABCR4412N1Z5",
			PartyPhone:  "919829144510",
			PartyState:  "Rajasthan",
			SupplyType:  "INTRA_STATE",
			SubTotal:    79000,
			TotalCGST:   1975,
			TotalSGST:   1975,
			TotalTax:    3950,
			GrandTotal:  82950,
			WithChallan: true,
			Challan: &models.DeliveryChallan{
				ChallanNo:    "DC-2026-0412",
				ChallanDate:  "21 Nov 2026",
				VehicleNo:    "RJ-14-GC-4829",
				Transporter:  "Jaipur Local Tempo Union",
				DispatchFrom: "Vishwakarma Mandi Yard, Jaipur",
				DeliveryTo:   "Ramesh Traders, Jaipur",
				Packages:     35,
				Status:       "DISPATCHED",
			},
			Status:             "SAVED",
			VoiceSourceSummary: "Voice bill · 20 carton Fortune Oil + 15 bori Basmati Rice",
			CreatedAt:          "2026-11-21T16:40:00+05:30",
		},
	}

	s.activities = []models.ActivityLog{
		{
			ID:          "act-1",
			Timestamp:   "11:20 AM",
			Intent:      "GST_INVOICE",
			Title:       "Voice GST Bill #VV-2026-1038",
			Detail:      "Ramesh Traders · 20 ctn Fortune Oil + 15 bori Basmati Rice (Challan DC-2026-0412)",
			AmountLabel: "₹82,950",
		},
		{
			ID:          "act-2",
			Timestamp:   "10:05 AM",
			Intent:      "STOCK_RATE_LOOKUP",
			Title:       "Countertop Stock Query",
			Detail:      "Asian Paints 20L · 24 buckets in Rack C-11 · Verma ji last rate ₹4,420",
			AmountLabel: "₹4,420/bucket",
		},
		{
			ID:          "act-3",
			Timestamp:   "09:30 AM",
			Intent:      "UDHARI_REMINDER",
			Title:       "Udhari Alert Flagged",
			Detail:      "Sharma Kirana & General Store · 22 days overdue on #VV-2026-1042",
			AmountLabel: "₹35,000",
		},
	}

	s.recoveredToday = 14500
	s.parchisCount = 14
	s.invoiceSeq = 1043
	s.challanSeq = 413
}

// Presets returns the hackathon demo voice presets.
func (s *Store) Presets() []models.VoicePreset {
	return []models.VoicePreset{
		{
			ID:            "preset-gst-bill",
			WorkflowTag:   "Workflow 1 · One-Breath GST Bill",
			Title:         "Ramesh Traders GST Bill + Challan",
			HindiTitle:    "रमेश ट्रेडर्स का 5% GST बिल + चालान",
			Transcript:    "Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan.",
			NoisyVariant:  "Arre bhaiya... matlab Ramesh traders ko 25 carton Fortune oil aur haan 10 bori basmati rice ka bill banao 5% GST pe with delivery challan.",
			ExpectedFocus: "Extracts party, HSN 1512 & 1006, CGST/SGST split, and Delivery Challan",
		},
		{
			ID:            "preset-udhari",
			WorkflowTag:   "Workflow 2 · Culturally Calibrated Udhari",
			Title:         "Sharma ji ₹35,000 Polite Reminder + UPI QR",
			HindiTitle:    "शर्मा जी को ₹35,000 उधारी रिमाइंडर + UPI QR",
			Transcript:    "Sharma ji ka 35,000 baki hai, unhe polite payment reminder draft karo with UPI QR.",
			NoisyVariant:  "Suno... woh Sharma ji ka 35,000 baki hai na, unhe polite payment reminder draft karo with UPI QR.",
			ExpectedFocus: "Drafts 3-tier Hinglish recovery copy + scannable UPI QR & WhatsApp link",
		},
		{
			ID:            "preset-stock-rate",
			WorkflowTag:   "Workflow 3 · Countertop Stock & Rate",
			Title:         "Asian Paints 20L Stock & Verma ji Last Rate",
			HindiTitle:    "एशियन पेंट्स 20L स्टॉक और वर्मा जी का पिछला रेट",
			Transcript:    "Asian Paints 20 litre ka stock aur last rate Verma ji ka?",
			NoisyVariant:  "Ek second... Asian Paints 20 litre ka stock aur last rate Verma ji ka kya lagaya tha?",
			ExpectedFocus: "Instant godown rack lookup + Verma Hardware historical rate delta",
		},
		{
			ID:            "preset-igst-interstate",
			WorkflowTag:   "Bonus · Inter-State IGST Bill",
			Title:         "Agarwal Supermart (Delhi) 18% IGST",
			HindiTitle:    "अग्रवाल सुपरमार्ट (दिल्ली) IGST बिल",
			Transcript:    "Agarwal Supermart ko 15 carton Surf Excel aur 8 carton Haldiram bhujia ka bill banao.",
			NoisyVariant:  "Agarwal Supermart Delhi ko 15 carton Surf Excel aur 8 carton Haldiram bhujia ka pakka bill banao.",
			ExpectedFocus: "Auto-detects Rajasthan -> Delhi inter-state supply and applies IGST",
		},
	}
}

func (s *Store) Merchant() models.MerchantProfile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.merchant
}

func (s *Store) Parties() []models.Party {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Party, len(s.parties))
	copy(out, s.parties)
	return out
}

func (s *Store) Inventory() []models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Product, len(s.inventory))
	copy(out, s.inventory)
	return out
}

func (s *Store) RateHistory() []models.RateHistoryEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.RateHistoryEntry, len(s.rateHistory))
	copy(out, s.rateHistory)
	return out
}

func (s *Store) Invoices() []models.Invoice {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Invoice, len(s.invoices))
	copy(out, s.invoices)
	return out
}

// FindPartyByID looks up a party by ID.
func (s *Store) FindPartyByID(id string) (models.Party, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.parties {
		if p.ID == id {
			return p, true
		}
	}
	return models.Party{}, false
}

// FindProductByID looks up a product by ID.
func (s *Store) FindProductByID(id string) (models.Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.inventory {
		if p.ID == id {
			return p, true
		}
	}
	return models.Product{}, false
}

// NextSequenceNumbers peeks at the next invoice and challan identifiers.
func (s *Store) NextSequenceNumbers() (string, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fmt.Sprintf("VV-2026-%d", s.invoiceSeq), fmt.Sprintf("DC-2026-%04d", s.challanSeq)
}

// SaveInvoice commits an invoice, deducts godown stock, updates party balance & rate history.
func (s *Store) SaveInvoice(inv models.Invoice) models.Invoice {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if inv.InvoiceNo == "" || strings.HasPrefix(inv.InvoiceNo, "DRAFT-") {
		inv.InvoiceNo = fmt.Sprintf("VV-2026-%d", s.invoiceSeq)
		s.invoiceSeq++
	} else if inv.InvoiceNo == fmt.Sprintf("VV-2026-%d", s.invoiceSeq) {
		s.invoiceSeq++
	}

	if inv.WithChallan && inv.Challan != nil {
		if inv.Challan.ChallanNo == "" || inv.Challan.ChallanNo == fmt.Sprintf("DC-2026-%04d", s.challanSeq) {
			inv.Challan.ChallanNo = fmt.Sprintf("DC-2026-%04d", s.challanSeq)
			s.challanSeq++
		}
		inv.Challan.Status = "DISPATCHED"
	}

	inv.ID = fmt.Sprintf("inv-%d", now.UnixMilli())
	inv.Status = "SAVED"
	if inv.InvoiceDate == "" {
		inv.InvoiceDate = now.Format("02 Jan 2006")
	}
	inv.CreatedAt = now.Format(time.RFC3339)

	// Deduct inventory stock & append rate history
	for idx, item := range inv.Items {
		for i := range s.inventory {
			if s.inventory[i].ID == item.ProductID {
				s.inventory[i].StockQty -= item.Quantity
				if s.inventory[i].StockQty < 0 {
					s.inventory[i].StockQty = 0
				}
				inv.Items[idx].StockAfter = s.inventory[i].StockQty
				break
			}
		}
		if inv.PartyID != "" && item.ProductID != "" {
			s.rateHistory = append([]models.RateHistoryEntry{
				{
					ID:        fmt.Sprintf("rh-%d-%d", now.UnixMilli(), idx),
					PartyID:   inv.PartyID,
					PartyName: inv.PartyName,
					ProductID: item.ProductID,
					InvoiceNo: inv.InvoiceNo,
					Date:      inv.InvoiceDate,
					Quantity:  item.Quantity,
					Unit:      item.Unit,
					Rate:      item.Rate,
					GSTSlab:   item.GSTRate,
					Note:      "Voice-billed pakka GST rate",
				},
			}, s.rateHistory...)
		}
	}

	// Update party balance
	for i := range s.parties {
		if s.parties[i].ID == inv.PartyID {
			s.parties[i].Outstanding += inv.GrandTotal
			s.parties[i].LastBillNo = inv.InvoiceNo
			s.parties[i].LastBillDate = inv.InvoiceDate
			break
		}
	}

	s.invoices = append([]models.Invoice{inv}, s.invoices...)
	s.parchisCount++

	detail := fmt.Sprintf("%s · %d items", inv.PartyName, len(inv.Items))
	if inv.WithChallan && inv.Challan != nil {
		detail += fmt.Sprintf(" (Challan %s)", inv.Challan.ChallanNo)
	}
	s.activities = append([]models.ActivityLog{
		{
			ID:          fmt.Sprintf("act-%d", now.UnixMilli()),
			Timestamp:   now.Format("03:04 PM"),
			Intent:      "GST_INVOICE",
			Title:       fmt.Sprintf("Saved Pakka Bill #%s", inv.InvoiceNo),
			Detail:      detail,
			AmountLabel: fmt.Sprintf("₹%.0f", inv.GrandTotal),
		},
	}, s.activities...)

	return inv
}

// SettleUdhari records a payment received from a party and updates overdue stats.
func (s *Store) SettleUdhari(partyID string, amount float64, mode, refNote string) (models.Party, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for i := range s.parties {
		if s.parties[i].ID == partyID {
			if amount <= 0 || amount > s.parties[i].Outstanding {
				amount = s.parties[i].Outstanding
			}
			s.parties[i].Outstanding -= amount
			if s.parties[i].Outstanding <= 1 {
				s.parties[i].Outstanding = 0
				s.parties[i].OverdueDays = 0
			}
			s.recoveredToday += amount
			if mode == "" {
				mode = "UPI"
			}
			s.activities = append([]models.ActivityLog{
				{
					ID:          fmt.Sprintf("act-%d", now.UnixMilli()),
					Timestamp:   now.Format("03:04 PM"),
					Intent:      "UDHARI_SETTLED",
					Title:       fmt.Sprintf("Payment Received (%s)", mode),
					Detail:      fmt.Sprintf("%s settled %s", s.parties[i].Name, refNote),
					AmountLabel: fmt.Sprintf("+₹%.0f", amount),
				},
			}, s.activities...)
			return s.parties[i], true
		}
	}
	return models.Party{}, false
}

// LogActivity appends a custom audit item (e.g., reminder sent).
func (s *Store) LogActivity(intent, title, detail, amountLabel string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.activities = append([]models.ActivityLog{
		{
			ID:          fmt.Sprintf("act-%d", now.UnixMilli()),
			Timestamp:   now.Format("03:04 PM"),
			Intent:      intent,
			Title:       title,
			Detail:      detail,
			AmountLabel: amountLabel,
		},
	}, s.activities...)
	if len(s.activities) > 25 {
		s.activities = s.activities[:25]
	}
}

// Snapshot returns the full dashboard state.
func (s *Store) Snapshot(engineMode string, zeroKeyMode bool, cloudFlags map[string]bool) models.DashboardSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var totalOverdue float64
	for _, p := range s.parties {
		totalOverdue += p.Outstanding
	}

	lowStock := 0
	for _, item := range s.inventory {
		if item.StockQty <= item.ReorderLevel {
			lowStock++
		}
	}

	challans := 0
	for _, inv := range s.invoices {
		if inv.WithChallan {
			challans++
		}
	}

	partiesCopy := make([]models.Party, len(s.parties))
	copy(partiesCopy, s.parties)
	invCopy := make([]models.Product, len(s.inventory))
	copy(invCopy, s.inventory)
	billsCopy := make([]models.Invoice, len(s.invoices))
	copy(billsCopy, s.invoices)
	ratesCopy := make([]models.RateHistoryEntry, len(s.rateHistory))
	copy(ratesCopy, s.rateHistory)
	actsCopy := make([]models.ActivityLog, len(s.activities))
	copy(actsCopy, s.activities)

	return models.DashboardSnapshot{
		Merchant:        s.merchant,
		EngineMode:      engineMode,
		ZeroKeyMode:     zeroKeyMode,
		CloudConfigured: cloudFlags,
		Stats: models.DashboardStats{
			TotalOverdueUdhari:   totalOverdue,
			RecoveredToday:       s.recoveredToday,
			InvoicesGenerated:    len(s.invoices),
			ChallansIssued:       challans,
			LowStockCount:        lowStock,
			MinutesSavedToday:    len(s.invoices)*18 + 42,
			ManualFieldsBypassed: len(s.invoices) * 22,
			ParchisDigitized:     s.parchisCount,
		},
		Presets:     s.Presets(),
		Parties:     partiesCopy,
		Inventory:   invCopy,
		Invoices:    billsCopy,
		RateHistory: ratesCopy,
		Activities:  actsCopy,
	}
}
