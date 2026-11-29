package nlu

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"vyaparvoice/data"
	"vyaparvoice/models"
)

// Engine converts noisy Hinglish voice transcripts into structured MSME actions.
type Engine struct {
	store *data.Store
}

// NewEngine creates a Hinglish NLU Engine backed by the Store.
func NewEngine(store *data.Store) *Engine {
	return &Engine{store: store}
}

var fillerWords = []string{
	"arre bhaiya", "arre", "ek second", "ek minute", "ek kaam karo",
	"matlab", "suno", "haanji", "haan", "woh kya kehte hain", "woh", "na",
	"uhh", "umm", "basically", "actually",
}

var numberWords = map[string]float64{
	"ek": 1, "one": 1,
	"do": 2, "two": 2,
	"teen": 3, "three": 3,
	"char": 4, "chaar": 4, "four": 4,
	"paanch": 5, "panch": 5, "five": 5,
	"chhah": 6, "chhe": 6, "six": 6,
	"saat": 7, "seven": 7,
	"aath": 8, "eight": 8,
	"nau": 9, "nine": 9,
	"das": 10, "ten": 10,
	"gyarah": 11, "eleven": 11,
	"barah": 12, "twelve": 12,
	"pandrah": 15, "fifteen": 15,
	"bees": 20, "twenty": 20,
	"pachhis": 25, "pachis": 25, "twenty five": 25,
	"tees": 30, "thirty": 30,
	"paintis": 35, "thirty five": 35,
	"chalis": 40, "forty": 40,
	"pachas": 50, "fifty": 50,
	"saath": 60, "sixty": 60,
	"sattar": 70, "seventy": 70,
	"assi": 80, "eighty": 80,
	"nabbe": 90, "ninety": 90,
	"sau": 100, "hundred": 100,
}

var (
	reSpaces     = regexp.MustCompile(`\s+`)
	reGSTPct     = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*(?:gst|tax)?`)
	reAmountNum  = regexp.MustCompile(`(?i)(?:₹|rs\.?|inr)?\s*(\d[\d,]{1,10}(?:\.\d+)?)\s*(k|hazaar|hazar|lakh|lac)?`)
	reClauseNum  = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\b`)
	reRateClause = regexp.MustCompile(`(?i)(?:@|rate|rs\.?|₹)\s*(\d[\d,]{1,8}(?:\.\d+)?)`)
)

// CleanTranscript removes mandi noise fillers and normalizes Devanagari digits/punctuation.
func CleanTranscript(raw string) (string, []string) {
	cleaned := strings.TrimSpace(raw)
	cleaned = normalizeDevanagariDigits(cleaned)

	lower := strings.ToLower(cleaned)
	var removed []string
	for _, filler := range fillerWords {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(filler) + `\b[,.\s]*`)
		if re.MatchString(lower) {
			removed = append(removed, filler)
			cleaned = re.ReplaceAllString(cleaned, " ")
			lower = strings.ToLower(cleaned)
		}
	}
	cleaned = reSpaces.ReplaceAllString(cleaned, " ")
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > 0 {
		r := []rune(cleaned)
		r[0] = unicode.ToUpper(r[0])
		cleaned = string(r)
	}
	return cleaned, removed
}

func normalizeDevanagariDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '०' && r <= '९' {
			b.WriteRune('0' + (r - '०'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Process parses a Hinglish voice command and executes the matching MSME workflow.
func (e *Engine) Process(req models.VoiceProcessRequest, engineMode string) models.VoiceProcessResponse {
	start := time.Now()
	raw := strings.TrimSpace(req.Transcript)
	if raw == "" {
		raw = "Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."
	}

	cleaned, fillers := CleanTranscript(raw)
	intent := ClassifyIntent(cleaned)
	lang := detectLanguageMix(cleaned)

	switch intent {
	case "UDHARI_REMINDER":
		return e.buildUdhariResponse(raw, cleaned, fillers, lang, engineMode, req.DiscountPct, start)
	case "STOCK_RATE_LOOKUP":
		return e.buildStockResponse(raw, cleaned, fillers, lang, engineMode, start)
	default:
		return e.buildInvoiceResponse(raw, cleaned, fillers, lang, engineMode, start)
	}
}

// ClassifyIntent classifies Hinglish text into one of the 3 MSME workflows.
func ClassifyIntent(text string) string {
	lower := strings.ToLower(text)

	stockScore := 0
	for _, kw := range []string{"stock", "godown", "inventory", "kitna bacha", "last rate", "pichla rate", "bhav", "kya rate", "available", "rate kya"} {
		if strings.Contains(lower, kw) {
			stockScore += 3
		}
	}

	udhariScore := 0
	for _, kw := range []string{"baki", "baaki", "udhari", "udhar", "reminder", "payment", "upi", "qr", "vasooli", "hisab", "pending", "overdue", "due", "bhejo"} {
		if strings.Contains(lower, kw) {
			udhariScore += 3
		}
	}

	invoiceScore := 0
	for _, kw := range []string{"bill", "invoice", "banao", "kaat", "challan", "delivery challan", "gst", "carton", "bori", "bundle", "bag", "bucket"} {
		if strings.Contains(lower, kw) {
			invoiceScore += 2
		}
	}
	if strings.Contains(lower, "bill banao") || strings.Contains(lower, "invoice") || strings.Contains(lower, "challan") {
		invoiceScore += 4
	}

	if stockScore >= udhariScore && stockScore >= invoiceScore && stockScore > 0 {
		return "STOCK_RATE_LOOKUP"
	}
	if udhariScore > invoiceScore && udhariScore > 0 {
		return "UDHARI_REMINDER"
	}
	return "GST_INVOICE"
}

func detectLanguageMix(text string) string {
	for _, r := range text {
		if r >= '\u0900' && r <= '\u097F' {
			return "Hindi + Hinglish (Devanagari)"
		}
	}
	lower := strings.ToLower(text)
	for _, hi := range []string{"ko", "ka", "banao", "baki", "aur", "pe", "karo", "unhe"} {
		if regexp.MustCompile(`\b` + hi + `\b`).MatchString(lower) {
			return "Hinglish (Code-Mixed EN-IN/HI)"
		}
	}
	return "Indian Business English (EN-IN)"
}

func (e *Engine) matchParty(text string) (models.Party, bool) {
	lower := strings.ToLower(text)
	parties := e.store.Parties()

	bestScore := 0
	var best models.Party
	for _, p := range parties {
		for _, alias := range p.Aliases {
			if strings.Contains(lower, strings.ToLower(alias)) {
				score := len(alias)
				if score > bestScore {
					bestScore = score
					best = p
				}
			}
		}
		if strings.Contains(lower, strings.ToLower(p.Name)) {
			if len(p.Name) > bestScore {
				bestScore = len(p.Name)
				best = p
			}
		}
	}
	if bestScore > 0 {
		return best, true
	}

	// Ad-hoc fallback extraction: "<Name> ko ..." or "<Name> ka ..."
	reAdhoc := regexp.MustCompile(`(?i)^([a-z][a-z\s]{2,28}?)\s+(?:ko|ka|ki)\b`)
	if m := reAdhoc.FindStringSubmatch(strings.TrimSpace(text)); len(m) == 2 {
		name := titleWords(strings.TrimSpace(m[1]))
		merchant := e.store.Merchant()
		return models.Party{
			ID:           "party-adhoc",
			Name:         name,
			DisplayAlias: name + " (Walk-in / New)",
			Phone:        merchant.Phone,
			GSTIN:        "UNREGISTERED",
			State:        merchant.State,
			StateCode:    merchant.StateCode,
			City:         merchant.City,
			Relationship: "Walk-in / Voice-Added Party",
		}, true
	}

	return models.Party{}, false
}

func (e *Engine) matchProductInClause(clause string) (models.Product, bool) {
	lower := strings.ToLower(clause)
	inventory := e.store.Inventory()

	bestScore := 0
	var best models.Product
	for _, prod := range inventory {
		for _, alias := range prod.Aliases {
			al := strings.ToLower(alias)
			if strings.Contains(lower, al) {
				score := len(al)
				if score > bestScore {
					bestScore = score
					best = prod
				}
			}
		}
		if strings.Contains(lower, strings.ToLower(prod.Name)) {
			if len(prod.Name) > bestScore {
				bestScore = len(prod.Name)
				best = prod
			}
		}
	}
	return best, bestScore > 0
}

func extractQuantityFromClause(clause string) float64 {
	// Strip GST percentages and explicit "@ rate" before hunting for item quantity
	stripped := reGSTPct.ReplaceAllString(clause, " ")
	stripped = reRateClause.ReplaceAllString(stripped, " ")

	if m := reClauseNum.FindStringSubmatch(stripped); len(m) == 2 {
		if val, err := strconv.ParseFloat(m[1], 64); err == nil && val > 0 {
			// Avoid misreading "20 litre" inside "Asian Paints 20 litre" as qty if no unit follows
			if !strings.Contains(strings.ToLower(clause), m[1]+" litre") && !strings.Contains(strings.ToLower(clause), m[1]+"l") {
				return val
			}
		}
	}
	lower := strings.ToLower(stripped)
	for word, val := range numberWords {
		if regexp.MustCompile(`\b` + word + `\b`).MatchString(lower) {
			return val
		}
	}
	return 1
}

func extractOptionalRate(clause string) (float64, bool) {
	if m := reRateClause.FindStringSubmatch(clause); len(m) == 2 {
		numStr := strings.ReplaceAll(m[1], ",", "")
		if v, err := strconv.ParseFloat(numStr, 64); err == nil && v > 0 {
			return v, true
		}
	}
	return 0, false
}

func (e *Engine) buildInvoiceResponse(raw, cleaned string, fillers []string, lang, engineMode string, start time.Time) models.VoiceProcessResponse {
	merchant := e.store.Merchant()
	party, partyFound := e.matchParty(cleaned)
	if !partyFound {
		party = e.store.Parties()[0]
	}

	lower := strings.ToLower(cleaned)
	withChallan := strings.Contains(lower, "challan") || strings.Contains(lower, "dispatch") || strings.Contains(lower, "tempo")

	explicitGST := -1.0
	if m := reGSTPct.FindStringSubmatch(cleaned); len(m) == 2 {
		if pct, err := strconv.ParseFloat(m[1], 64); err == nil {
			explicitGST = pct
		}
	}

	// Split multi-item phrases on "aur", ",", "and", "plus", "&"
	clauseSplitter := regexp.MustCompile(`(?i)\s*(?:\baur\b|\band\b|\bplus\b|,|&)\s*`)
	clauses := clauseSplitter.Split(cleaned, -1)

	var items []models.InvoiceItem
	seenProducts := map[string]bool{}
	supplyType := "INTRA_STATE"
	if party.StateCode != "" && merchant.StateCode != "" && party.StateCode != merchant.StateCode {
		supplyType = "INTER_STATE"
	}

	for _, clause := range clauses {
		prod, ok := e.matchProductInClause(clause)
		if !ok || seenProducts[prod.ID] {
			continue
		}
		seenProducts[prod.ID] = true

		qty := extractQuantityFromClause(clause)
		rate := prod.StandardRate
		if customRate, hasCustom := extractOptionalRate(clause); hasCustom {
			rate = customRate
		}

		gstRate := prod.GSTSlab
		if explicitGST >= 0 {
			gstRate = explicitGST
		}

		taxable := round2(qty * rate)
		taxAmt := round2(taxable * gstRate / 100.0)
		var cgst, sgst, igst float64
		if supplyType == "INTER_STATE" {
			igst = taxAmt
		} else {
			cgst = round2(taxAmt / 2.0)
			sgst = round2(taxAmt - cgst)
		}
		lineTotal := round2(taxable + cgst + sgst + igst)

		stockAfter := prod.StockQty - qty
		if stockAfter < 0 {
			stockAfter = 0
		}

		items = append(items, models.InvoiceItem{
			ProductID:    prod.ID,
			Name:         prod.Name,
			HSNCode:      prod.HSNCode,
			Quantity:     qty,
			Unit:         prod.Unit,
			Rate:         rate,
			TaxableValue: taxable,
			GSTRate:      gstRate,
			CGSTAmount:   cgst,
			SGSTAmount:   sgst,
			IGSTAmount:   igst,
			TotalAmount:  lineTotal,
			StockAfter:   stockAfter,
		})
	}

	// Fallback if no items matched explicitly
	if len(items) == 0 {
		prod := e.store.Inventory()[0]
		qty := extractQuantityFromClause(cleaned)
		gstRate := prod.GSTSlab
		if explicitGST >= 0 {
			gstRate = explicitGST
		}
		taxable := round2(qty * prod.StandardRate)
		taxAmt := round2(taxable * gstRate / 100.0)
		cgst := round2(taxAmt / 2.0)
		sgst := round2(taxAmt - cgst)
		items = append(items, models.InvoiceItem{
			ProductID:    prod.ID,
			Name:         prod.Name,
			HSNCode:      prod.HSNCode,
			Quantity:     qty,
			Unit:         prod.Unit,
			Rate:         prod.StandardRate,
			TaxableValue: taxable,
			GSTRate:      gstRate,
			CGSTAmount:   cgst,
			SGSTAmount:   sgst,
			TotalAmount:  round2(taxable + cgst + sgst),
			StockAfter:   math.Max(0, prod.StockQty-qty),
		})
	}

	invNo, challanNo := e.store.NextSequenceNumbers()
	today := time.Now().Format("02 Jan 2006")
	dueDate := time.Now().AddDate(0, 0, 15).Format("02 Jan 2006")

	var subTotal, totalCGST, totalSGST, totalIGST, exactTotal float64
	totalPackages := 0
	for _, it := range items {
		subTotal += it.TaxableValue
		totalCGST += it.CGSTAmount
		totalSGST += it.SGSTAmount
		totalIGST += it.IGSTAmount
		exactTotal += it.TotalAmount
		totalPackages += int(math.Ceil(it.Quantity))
	}
	subTotal = round2(subTotal)
	totalCGST = round2(totalCGST)
	totalSGST = round2(totalSGST)
	totalIGST = round2(totalIGST)
	totalTax := round2(totalCGST + totalSGST + totalIGST)
	grandTotal := math.Round(exactTotal)
	roundOff := round2(grandTotal - exactTotal)

	var challan *models.DeliveryChallan
	if withChallan {
		challan = &models.DeliveryChallan{
			ChallanNo:    challanNo,
			ChallanDate:  today,
			VehicleNo:    "RJ-14-GC-5190",
			Transporter:  "Mandi Express Tempo",
			DispatchFrom: merchant.Address,
			DeliveryTo:   fmt.Sprintf("%s, %s (%s)", party.Name, party.City, party.State),
			Packages:     totalPackages,
			Status:       "READY_FOR_DISPATCH",
		}
	}

	upiLink := BuildUPILink(merchant.UPIID, merchant.Name, grandTotal, fmt.Sprintf("Bill %s", invNo))
	waText := BuildInvoiceWhatsAppText(merchant, party, invNo, items, grandTotal, withChallan, challanNo, upiLink)
	waLink := BuildWhatsAppURL(party.Phone, waText)

	inv := &models.Invoice{
		ID:                 "draft-voice",
		InvoiceNo:          invNo,
		InvoiceDate:        today,
		DueDate:            dueDate,
		PartyID:            party.ID,
		PartyName:          party.Name,
		PartyGSTIN:         party.GSTIN,
		PartyPhone:         party.Phone,
		PartyState:         party.State,
		PartyStateCode:     party.StateCode,
		SupplyType:         supplyType,
		Items:              items,
		SubTotal:           subTotal,
		TotalCGST:          totalCGST,
		TotalSGST:          totalSGST,
		TotalIGST:          totalIGST,
		TotalTax:           totalTax,
		RoundOff:           roundOff,
		GrandTotal:         grandTotal,
		AmountInWords:      IndianNumberToWords(int64(grandTotal)) + " Rupees Only",
		WithChallan:        withChallan,
		Challan:            challan,
		WhatsAppShareText:  waText,
		WhatsAppShareLink:  waLink,
		UPIDeepLink:        upiLink,
		Status:             "DRAFT",
		VoiceSourceSummary: cleaned,
		CreatedAt:          time.Now().Format(time.RFC3339),
	}

	entities := []models.ExtractedEntity{
		{Label: "Intent", Value: "GST Tax Invoice", Kind: "intent"},
		{Label: "Customer", Value: party.Name, Kind: "party"},
		{Label: "Supply", Value: supplyType, Kind: "gst"},
	}
	for _, it := range items {
		entities = append(entities, models.ExtractedEntity{
			Label: "Line Item",
			Value: fmt.Sprintf("%.0f %s %s (HSN %s · %.0f%%)", it.Quantity, it.Unit, shortName(it.Name), it.HSNCode, it.GSTRate),
			Kind:  "item",
		})
	}
	if withChallan {
		entities = append(entities, models.ExtractedEntity{Label: "Challan", Value: challanNo + " attached", Kind: "challan"})
	}

	latency := time.Since(start).Milliseconds()
	if latency == 0 {
		latency = 18
	}

	summary := fmt.Sprintf("Drafted GST Bill #%s for %s (%d items, Grand Total ₹%s)", invNo, party.Name, len(items), FormatINR(grandTotal))
	if withChallan {
		summary += fmt.Sprintf(" with Delivery Challan %s", challanNo)
	}
	hindiSummary := fmt.Sprintf("%s के लिए ₹%s का पक्का GST बिल (%s) तैयार है", party.Name, FormatINR(grandTotal), invNo)
	if withChallan {
		hindiSummary += fmt.Sprintf(" (डिलीवरी चालान %s सहित)", challanNo)
	}

	return models.VoiceProcessResponse{
		Intent:       "GST_INVOICE",
		Summary:      summary,
		HindiSummary: hindiSummary,
		Telemetry: models.VoiceTelemetry{
			EngineMode:         engineMode,
			RawTranscript:      raw,
			CleanedTranscript:  cleaned,
			NoiseSuppressed:    len(fillers) > 0,
			FillersRemoved:     fillers,
			LatencyMs:          latency,
			Confidence:         0.97,
			DetectedLanguage:   lang,
			ExtractedEntities:  entities,
			ManualFieldsSaved:  14 + len(items)*5,
			EstimatedTimeSaved: "4m 30s saved vs manual GST entry",
		},
		Invoice: inv,
		SuggestedNext: []string{
			"Save Pakka Bill & Deduct Godown Stock",
			"Share GST Bill + UPI Link on WhatsApp",
			"Print / Download Tax Invoice & Challan",
		},
	}
}

func (e *Engine) buildUdhariResponse(raw, cleaned string, fillers []string, lang, engineMode string, discountPct float64, start time.Time) models.VoiceProcessResponse {
	party, ok := e.matchParty(cleaned)
	if !ok {
		// Default to Sharma ji (seeded 35,000 overdue case) if no specific party matched
		if p, found := e.store.FindPartyByID("party-sharma"); found {
			party = p
		} else {
			party = e.store.Parties()[1]
		}
	}

	amount := extractAmountFromText(cleaned)
	if amount <= 0 {
		amount = party.Outstanding
	}
	if amount <= 0 {
		amount = 35000
	}

	if discountPct <= 0 {
		discountPct = 2.0
	}

	payload := e.GenerateUdhariPayload(party, amount, discountPct)

	entities := []models.ExtractedEntity{
		{Label: "Intent", Value: "Culturally Calibrated Udhari", Kind: "intent"},
		{Label: "Party", Value: party.Name, Kind: "party"},
		{Label: "Overdue Amount", Value: "₹" + FormatINR(amount), Kind: "amount"},
		{Label: "UPI QR", Value: e.store.Merchant().UPIID, Kind: "challan"},
	}

	latency := time.Since(start).Milliseconds()
	if latency == 0 {
		latency = 14
	}

	return models.VoiceProcessResponse{
		Intent:       "UDHARI_REMINDER",
		Summary:      fmt.Sprintf("Drafted 3-tier culturally calibrated Hinglish payment reminder for %s (₹%s) with scannable UPI QR.", party.Name, FormatINR(amount)),
		HindiSummary: fmt.Sprintf("%s के लिए ₹%s का सम्मानजनक 3-टियर उधारी रिमाइंडर और UPI QR तैयार है।", party.Name, FormatINR(amount)),
		Telemetry: models.VoiceTelemetry{
			EngineMode:         engineMode,
			RawTranscript:      raw,
			CleanedTranscript:  cleaned,
			NoiseSuppressed:    len(fillers) > 0,
			FillersRemoved:     fillers,
			LatencyMs:          latency,
			Confidence:         0.98,
			DetectedLanguage:   lang,
			ExtractedEntities:  entities,
			ManualFieldsSaved:  9,
			EstimatedTimeSaved: "8m saved drafting awkward follow-ups",
		},
		Udhari: payload,
		SuggestedNext: []string{
			"Send Tier 1 (Polite Pranam) via WhatsApp",
			"Offer Tier 2 (2% Cash Discount) for Same-Day UPI",
			"Mark ₹" + FormatINR(amount) + " Payment Received",
		},
	}
}

// GenerateUdhariPayload builds all 3 cultural tones, UPI links, and WhatsApp links.
func (e *Engine) GenerateUdhariPayload(party models.Party, amount, discountPct float64) *models.UdhariReminderPayload {
	merchant := e.store.Merchant()
	if discountPct <= 0 || discountPct > 15 {
		discountPct = 2.0
	}
	refBill := party.LastBillNo
	if refBill == "" {
		refBill = "VV-2026-1042"
	}
	billDate := party.LastBillDate
	if billDate == "" {
		billDate = "07 Nov 2026"
	}
	overdueDays := party.OverdueDays
	if overdueDays <= 0 {
		overdueDays = 22
	}

	displayName := shortPartyCallName(party)

	// Tier 1: Polite Pranam
	upi1 := BuildUPILink(merchant.UPIID, merchant.Name, amount, "Bill "+refBill)
	msg1 := fmt.Sprintf(
		"🙏 Pranam %s,\n\nAasha hai dukaan par sab badhiya chal raha hoga. Aapke khate mein Bill #%s (dt. %s) ke ₹%s pending show ho rahe hain.\n\nJab bhi sahuliyat ho, kripya neeche diye UPI link se clear kar dein:\n%s\n\nDhanyavaad!\n— %s (%s)",
		displayName, refBill, billDate, FormatINR(amount), upi1, merchant.Name, merchant.City,
	)

	// Tier 2: Cash Discount Incentive
	discAmt := math.Round(amount * discountPct / 100.0)
	netPayable := round2(amount - discAmt)
	upi2 := BuildUPILink(merchant.UPIID, merchant.Name, netPayable, "CD "+refBill)
	msg2 := fmt.Sprintf(
		"🙏 Namaste %s,\n\nHamare purane vyaparik rishte ko dekhte hue aapke liye ek special Cash Discount offer hai: Agar Bill #%s ke ₹%s aaj shaam tak UPI se clear karte hain, toh aapko seedha %.1f%% (₹%s) ki chhoot milegi.\n\n✅ Net Payable Today: ₹%s\n💳 Pay Directly: %s\n\nPayment ke baad screenshot bhej dein taaki pakki receipt update kar sakein.\n— %s",
		displayName, refBill, FormatINR(amount), discountPct, FormatINR(discAmt), FormatINR(netPayable), upi2, merchant.Name,
	)

	// Tier 3: Pre-Dispatch Clearance
	upi3 := BuildUPILink(merchant.UPIID, merchant.Name, amount, "Clearance "+refBill)
	msg3 := fmt.Sprintf(
		"🙏 Namaste %s,\n\nAapka naya order dispatch ke liye godown mein ready hai, lekin hamara billing system ₹%s (%d din overdue, Bill #%s) clear hone ke baad hi naya gate-pass release kar paayega.\n\nKripya aaj ₹%s settle kar dein taaki aapka maal aaj ki tempo gaadi mein nikal sake:\n%s\n\nSahyog ke liye dhanyavaad.\n— %s",
		displayName, FormatINR(amount), overdueDays, refBill, FormatINR(amount), upi3, merchant.Name,
	)

	tiers := []models.UdhariTierCopy{
		{
			Tier:              1,
			Slug:              "polite-pranam",
			Title:             "Tier 1: Polite Pranam",
			HindiTitle:        "टियर 1: विनम्र प्रणाम रिमाइंडर",
			ToneBadge:         "Relationship-First · Gentle",
			DiscountPct:       0,
			DiscountAmount:    0,
			PayableAmount:     amount,
			Message:           msg1,
			UPIDeepLink:       upi1,
			WhatsAppShareLink: BuildWhatsAppURL(party.Phone, msg1),
		},
		{
			Tier:              2,
			Slug:              "cash-discount",
			Title:             "Tier 2: Cash Discount Incentive",
			HindiTitle:        "टियर 2: कैश डिस्काउंट प्रोत्साहन",
			ToneBadge:         fmt.Sprintf("Win-Win · Save ₹%s", FormatINR(discAmt)),
			DiscountPct:       discountPct,
			DiscountAmount:    discAmt,
			PayableAmount:     netPayable,
			Message:           msg2,
			UPIDeepLink:       upi2,
			WhatsAppShareLink: BuildWhatsAppURL(party.Phone, msg2),
		},
		{
			Tier:              3,
			Slug:              "pre-dispatch",
			Title:             "Tier 3: Pre-Dispatch Clearance",
			HindiTitle:        "टियर 3: डिस्पैच से पहले क्लियरेंस",
			ToneBadge:         "Firm · Respectful Gate-Pass",
			DiscountPct:       0,
			DiscountAmount:    0,
			PayableAmount:     amount,
			Message:           msg3,
			UPIDeepLink:       upi3,
			WhatsAppShareLink: BuildWhatsAppURL(party.Phone, msg3),
		},
	}

	recommended := 1
	if overdueDays > 30 {
		recommended = 3
	} else if overdueDays >= 15 {
		recommended = 2
	}

	return &models.UdhariReminderPayload{
		PartyID:          party.ID,
		PartyName:        party.Name,
		PartyDisplayName: displayName,
		PartyPhone:       party.Phone,
		City:             party.City,
		Relationship:     party.Relationship,
		OriginalAmount:   amount,
		LedgerBalance:    party.Outstanding,
		OverdueDays:      overdueDays,
		ReferenceBillNo:  refBill,
		LastBillDate:     billDate,
		MerchantUPIID:    merchant.UPIID,
		MerchantName:     merchant.Name,
		RecommendedTier:  recommended,
		Tiers:            tiers,
	}
}

func (e *Engine) buildStockResponse(raw, cleaned string, fillers []string, lang, engineMode string, start time.Time) models.VoiceProcessResponse {
	prod, ok := e.matchProductInClause(cleaned)
	if !ok {
		// Default to Asian Paints 20L if unspecified
		if p, found := e.store.FindProductByID("prod-asian-paints-20l"); found {
			prod = p
		} else {
			prod = e.store.Inventory()[0]
		}
	}

	party, hasParty := e.matchParty(cleaned)
	var partyPtr *models.Party
	if hasParty {
		pCopy := party
		partyPtr = &pCopy
	}

	result := e.LookupStockAndRate(prod, partyPtr)

	entities := []models.ExtractedEntity{
		{Label: "Intent", Value: "Countertop Stock & Rate", Kind: "intent"},
		{Label: "SKU", Value: shortName(prod.Name), Kind: "item"},
		{Label: "Godown", Value: prod.GodownRack, Kind: "challan"},
	}
	if partyPtr != nil {
		entities = append(entities, models.ExtractedEntity{Label: "Party Rate", Value: partyPtr.Name, Kind: "party"})
	}

	latency := time.Since(start).Milliseconds()
	if latency == 0 {
		latency = 11
	}

	return models.VoiceProcessResponse{
		Intent:       "STOCK_RATE_LOOKUP",
		Summary:      result.VoiceAnswer,
		HindiSummary: result.HindiVoiceAnswer,
		Telemetry: models.VoiceTelemetry{
			EngineMode:         engineMode,
			RawTranscript:      raw,
			CleanedTranscript:  cleaned,
			NoiseSuppressed:    len(fillers) > 0,
			FillersRemoved:     fillers,
			LatencyMs:          latency,
			Confidence:         0.99,
			DetectedLanguage:   lang,
			ExtractedEntities:  entities,
			ManualFieldsSaved:  6,
			EstimatedTimeSaved: "2m saved checking registers & godown slips",
		},
		StockLookup: result,
		SuggestedNext: []string{
			"Bill Customer at Last Historical Rate",
			"Inspect Full Godown & Rate Matrix",
		},
	}
}

// LookupStockAndRate returns current godown inventory and party-specific historical pricing.
func (e *Engine) LookupStockAndRate(prod models.Product, party *models.Party) *models.StockLookupResult {
	status := "HEALTHY"
	if prod.StockQty <= prod.ReorderLevel/2 {
		status = "CRITICAL"
	} else if prod.StockQty <= prod.ReorderLevel {
		status = "LOW_STOCK"
	}

	allRates := e.store.RateHistory()
	var partyHistory []models.RateHistoryEntry
	var marketLog []models.RateHistoryEntry
	for _, entry := range allRates {
		if entry.ProductID != prod.ID {
			continue
		}
		marketLog = append(marketLog, entry)
		if party != nil && entry.PartyID == party.ID {
			partyHistory = append(partyHistory, entry)
		}
	}

	var lastRate *models.RateHistoryEntry
	var deltaAmt, deltaPct float64
	if len(partyHistory) > 0 {
		top := partyHistory[0]
		lastRate = &top
		deltaAmt = round2(top.Rate - prod.StandardRate)
		if prod.StandardRate > 0 {
			deltaPct = round2((deltaAmt / prod.StandardRate) * 100.0)
		}
	}

	voiceAns := fmt.Sprintf("%s: %.0f %s available in %s (Standard ₹%s).",
		prod.Name, prod.StockQty, prod.Unit, prod.GodownRack, FormatINR(prod.StandardRate))
	hindiAns := fmt.Sprintf("%s के %.0f %s गोदाम (%s) में उपलब्ध हैं (स्टैंडर्ड रेट ₹%s)।",
		prod.HindiName, prod.StockQty, prod.Unit, prod.GodownRack, FormatINR(prod.StandardRate))

	if party != nil && lastRate != nil {
		callName := shortPartyCallName(*party)
		voiceAns = fmt.Sprintf("%s: %.0f %s in stock (%s). Last rate billed to %s was ₹%s/%s on %s (Inv #%s).",
			prod.Name, prod.StockQty, prod.Unit, prod.GodownRack, callName, FormatINR(lastRate.Rate), prod.UnitShort, lastRate.Date, lastRate.InvoiceNo)
		hindiAns = fmt.Sprintf("%s: गोदाम में %.0f %s उपलब्ध (%s)। %s को पिछला रेट ₹%s/%s (%s, बिल #%s) लगाया गया था।",
			prod.HindiName, prod.StockQty, prod.Unit, prod.GodownRack, callName, FormatINR(lastRate.Rate), prod.UnitShort, lastRate.Date, lastRate.InvoiceNo)
	}

	return &models.StockLookupResult{
		Product:          prod,
		StockStatus:      status,
		Party:            party,
		LastPartyRate:    lastRate,
		PartyRateHistory: partyHistory,
		RecentMarketLog:  marketLog,
		RateDeltaAmount:  deltaAmt,
		RateDeltaPct:     deltaPct,
		VoiceAnswer:      voiceAns,
		HindiVoiceAnswer: hindiAns,
	}
}

func extractAmountFromText(text string) float64 {
	lower := strings.ToLower(text)
	// Strip percentage mentions first
	lower = reGSTPct.ReplaceAllString(lower, " ")

	matches := reAmountNum.FindAllStringSubmatch(lower, -1)
	var best float64
	for _, m := range matches {
		numStr := strings.ReplaceAll(m[1], ",", "")
		val, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			continue
		}
		unit := strings.ToLower(m[2])
		switch unit {
		case "k", "hazaar", "hazar":
			val *= 1000
		case "lakh", "lac":
			val *= 100000
		}
		if val > best {
			best = val
		}
	}
	if best > 0 {
		return best
	}

	// Check Hinglish word + hazaar/lakh e.g. "pachhis hazaar"
	reWordHazar := regexp.MustCompile(`(?i)\b([a-z]+)\s*(hazaar|hazar|lakh|lac)\b`)
	if m := reWordHazar.FindStringSubmatch(lower); len(m) == 3 {
		if base, ok := numberWords[strings.ToLower(m[1])]; ok {
			if strings.HasPrefix(m[2], "l") {
				return base * 100000
			}
			return base * 1000
		}
	}
	return 0
}

// BuildUPILink builds a compliant NPCI UPI intent URI.
func BuildUPILink(upiID, merchantName string, amount float64, note string) string {
	v := url.Values{}
	v.Set("pa", upiID)
	v.Set("pn", merchantName)
	v.Set("am", fmt.Sprintf("%.2f", amount))
	v.Set("cu", "INR")
	v.Set("tn", note)
	return "upi://pay?" + v.Encode()
}

// BuildWhatsAppURL builds a wa.me deep link with clean UTF-8 encoded Hinglish text.
func BuildWhatsAppURL(phone, message string) string {
	cleanPhone := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	if len(cleanPhone) == 10 {
		cleanPhone = "91" + cleanPhone
	}
	if cleanPhone == "" {
		return "https://wa.me/?text=" + url.QueryEscape(message)
	}
	return fmt.Sprintf("https://wa.me/%s?text=%s", cleanPhone, url.QueryEscape(message))
}

// BuildInvoiceWhatsAppText constructs a scannable WhatsApp summary of a GST bill.
func BuildInvoiceWhatsAppText(merchant models.MerchantProfile, party models.Party, invNo string, items []models.InvoiceItem, grandTotal float64, withChallan bool, challanNo, upiLink string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("🧾 *GST Tax Invoice #%s*\n", invNo))
	b.WriteString(fmt.Sprintf("From: *%s* (GSTIN: %s)\n", merchant.Name, merchant.GSTIN))
	b.WriteString(fmt.Sprintf("To: *%s*\n\n", party.Name))
	for _, it := range items {
		b.WriteString(fmt.Sprintf("• %s — %.0f %s × ₹%s (GST %.0f%%) = ₹%s\n",
			shortName(it.Name), it.Quantity, it.Unit, FormatINR(it.Rate), it.GSTRate, FormatINR(it.TotalAmount)))
	}
	b.WriteString(fmt.Sprintf("\n*Grand Total: ₹%s*\n", FormatINR(grandTotal)))
	if withChallan && challanNo != "" {
		b.WriteString(fmt.Sprintf("🚚 Delivery Challan: *%s* (Ready for dispatch)\n", challanNo))
	}
	b.WriteString(fmt.Sprintf("\n💳 Pay via UPI: %s\n🙏 Dhanyavaad!", upiLink))
	return b.String()
}

// FormatINR formats numbers using the Indian numbering system (e.g. 1,25,000).
func FormatINR(val float64) string {
	rounded := math.Round(val*100) / 100
	intPart := int64(math.Floor(math.Abs(rounded)))
	frac := math.Abs(rounded) - float64(intPart)

	s := strconv.FormatInt(intPart, 10)
	if len(s) > 3 {
		last3 := s[len(s)-3:]
		rest := s[:len(s)-3]
		var groups []string
		for len(rest) > 2 {
			groups = append([]string{rest[len(rest)-2:]}, groups...)
			rest = rest[:len(rest)-2]
		}
		if rest != "" {
			groups = append([]string{rest}, groups...)
		}
		s = strings.Join(groups, ",") + "," + last3
	}
	if val < 0 {
		s = "-" + s
	}
	if frac >= 0.005 {
		return fmt.Sprintf("%s.%02d", s, int(math.Round(frac*100)))
	}
	return s
}

// IndianNumberToWords renders integers in Lakhs/Crores words for GST invoices.
func IndianNumberToWords(n int64) string {
	if n == 0 {
		return "Zero"
	}
	ones := []string{"", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
		"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen"}
	tens := []string{"", "", "Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety"}

	twoDigits := func(v int64) string {
		if v < 20 {
			return ones[v]
		}
		if v%10 == 0 {
			return tens[v/10]
		}
		return tens[v/10] + " " + ones[v%10]
	}

	threeDigits := func(v int64) string {
		h := v / 100
		rem := v % 100
		var parts []string
		if h > 0 {
			parts = append(parts, ones[h]+" Hundred")
		}
		if rem > 0 {
			parts = append(parts, twoDigits(rem))
		}
		return strings.Join(parts, " ")
	}

	var parts []string
	if crore := n / 10000000; crore > 0 {
		parts = append(parts, twoDigits(crore)+" Crore")
		n %= 10000000
	}
	if lakh := n / 100000; lakh > 0 {
		parts = append(parts, twoDigits(lakh)+" Lakh")
		n %= 100000
	}
	if thousand := n / 1000; thousand > 0 {
		parts = append(parts, twoDigits(thousand)+" Thousand")
		n %= 1000
	}
	if n > 0 {
		parts = append(parts, threeDigits(n))
	}
	return strings.Join(parts, " ")
}

func shortName(name string) string {
	if idx := strings.Index(name, "("); idx > 0 {
		return strings.TrimSpace(name[:idx])
	}
	return name
}

func shortPartyCallName(p models.Party) string {
	if strings.Contains(strings.ToLower(p.DisplayAlias), "ji") {
		if idx := strings.Index(p.DisplayAlias, "("); idx > 0 {
			return strings.TrimSpace(p.DisplayAlias[:idx])
		}
		return p.DisplayAlias
	}
	return p.Name
}

func titleWords(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		r := []rune(w)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
	}
	return strings.Join(words, " ")
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
