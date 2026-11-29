package models

// MerchantProfile holds the active MSME seller's GST and UPI identity.
type MerchantProfile struct {
	Name       string `json:"name"`
	HindiName  string `json:"hindiName"`
	GSTIN      string `json:"gstin"`
	UPIID      string `json:"upiId"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	State      string `json:"state"`
	StateCode  string `json:"stateCode"`
	City       string `json:"city"`
	BankName   string `json:"bankName"`
	AccountRef string `json:"accountRef"`
}

// Party represents a B2B buyer, kirana retailer, or contractor in the ledger.
type Party struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	DisplayAlias  string   `json:"displayAlias"`
	Aliases       []string `json:"aliases"`
	Phone         string   `json:"phone"`
	GSTIN         string   `json:"gstin"`
	State         string   `json:"state"`
	StateCode     string   `json:"stateCode"`
	City          string   `json:"city"`
	CreditLimit   float64  `json:"creditLimit"`
	Outstanding   float64  `json:"outstanding"`
	OverdueDays   int      `json:"overdueDays"`
	LastBillNo    string   `json:"lastBillNo"`
	LastBillDate  string   `json:"lastBillDate"`
	Relationship  string   `json:"relationship"`
	PreferredLang string   `json:"preferredLang"`
}

// Product represents an inventory SKU in the merchant's godown.
type Product struct {
	ID           string   `json:"id"`
	SKU          string   `json:"sku"`
	Name         string   `json:"name"`
	HindiName    string   `json:"hindiName"`
	Aliases      []string `json:"aliases"`
	Category     string   `json:"category"`
	HSNCode      string   `json:"hsnCode"`
	GSTSlab      float64  `json:"gstSlab"`
	Unit         string   `json:"unit"`
	UnitShort    string   `json:"unitShort"`
	GodownRack   string   `json:"godownRack"`
	StockQty     float64  `json:"stockQty"`
	ReorderLevel float64  `json:"reorderLevel"`
	StandardRate float64  `json:"standardRate"`
	MRP          float64  `json:"mrp"`
	BatchNo      string   `json:"batchNo"`
}

// RateHistoryEntry captures historical prices billed to a specific party.
type RateHistoryEntry struct {
	ID        string  `json:"id"`
	PartyID   string  `json:"partyId"`
	PartyName string  `json:"partyName"`
	ProductID string  `json:"productId"`
	InvoiceNo string  `json:"invoiceNo"`
	Date      string  `json:"date"`
	Quantity  float64 `json:"quantity"`
	Unit      string  `json:"unit"`
	Rate      float64 `json:"rate"`
	GSTSlab   float64 `json:"gstSlab"`
	Note      string  `json:"note"`
}

// InvoiceItem is a line item in a generated or saved GST invoice.
type InvoiceItem struct {
	ProductID    string  `json:"productId"`
	Name         string  `json:"name"`
	HSNCode      string  `json:"hsnCode"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	Rate         float64 `json:"rate"`
	TaxableValue float64 `json:"taxableValue"`
	GSTRate      float64 `json:"gstRate"`
	CGSTAmount   float64 `json:"cgstAmount"`
	SGSTAmount   float64 `json:"sgstAmount"`
	IGSTAmount   float64 `json:"igstAmount"`
	TotalAmount  float64 `json:"totalAmount"`
	StockAfter   float64 `json:"stockAfter"`
}

// DeliveryChallan captures dispatch metadata when requested with a bill.
type DeliveryChallan struct {
	ChallanNo    string `json:"challanNo"`
	ChallanDate  string `json:"challanDate"`
	VehicleNo    string `json:"vehicleNo"`
	Transporter  string `json:"transporter"`
	DispatchFrom string `json:"dispatchFrom"`
	DeliveryTo   string `json:"deliveryTo"`
	Packages     int    `json:"packages"`
	Status       string `json:"status"`
}

// Invoice represents a complete GST tax invoice (and optional Delivery Challan).
type Invoice struct {
	ID                 string           `json:"id"`
	InvoiceNo          string           `json:"invoiceNo"`
	InvoiceDate        string           `json:"invoiceDate"`
	DueDate            string           `json:"dueDate"`
	PartyID            string           `json:"partyId"`
	PartyName          string           `json:"partyName"`
	PartyGSTIN         string           `json:"partyGstin"`
	PartyPhone         string           `json:"partyPhone"`
	PartyState         string           `json:"partyState"`
	PartyStateCode     string           `json:"partyStateCode"`
	SupplyType         string           `json:"supplyType"` // "INTRA_STATE" or "INTER_STATE"
	Items              []InvoiceItem    `json:"items"`
	SubTotal           float64          `json:"subTotal"`
	TotalCGST          float64          `json:"totalCgst"`
	TotalSGST          float64          `json:"totalSgst"`
	TotalIGST          float64          `json:"totalIgst"`
	TotalTax           float64          `json:"totalTax"`
	RoundOff           float64          `json:"roundOff"`
	GrandTotal         float64          `json:"grandTotal"`
	AmountInWords      string           `json:"amountInWords"`
	WithChallan        bool             `json:"withChallan"`
	Challan            *DeliveryChallan `json:"challan,omitempty"`
	WhatsAppShareText  string           `json:"whatsappShareText"`
	WhatsAppShareLink  string           `json:"whatsappShareLink"`
	UPIDeepLink        string           `json:"upiDeepLink"`
	Status             string           `json:"status"` // "DRAFT" | "SAVED" | "PAID"
	VoiceSourceSummary string           `json:"voiceSourceSummary"`
	CreatedAt          string           `json:"createdAt"`
}

// UdhariTierCopy defines one culturally calibrated reminder tone.
type UdhariTierCopy struct {
	Tier              int     `json:"tier"`
	Slug              string  `json:"slug"`
	Title             string  `json:"title"`
	HindiTitle        string  `json:"hindiTitle"`
	ToneBadge         string  `json:"toneBadge"`
	DiscountPct       float64 `json:"discountPct"`
	DiscountAmount    float64 `json:"discountAmount"`
	PayableAmount     float64 `json:"payableAmount"`
	Message           string  `json:"message"`
	UPIDeepLink       string  `json:"upiDeepLink"`
	WhatsAppShareLink string  `json:"whatsappShareLink"`
}

// UdhariReminderPayload contains the complete recovery workflow output.
type UdhariReminderPayload struct {
	PartyID          string           `json:"partyId"`
	PartyName        string           `json:"partyName"`
	PartyDisplayName string           `json:"partyDisplayName"`
	PartyPhone       string           `json:"partyPhone"`
	City             string           `json:"city"`
	Relationship     string           `json:"relationship"`
	OriginalAmount   float64          `json:"originalAmount"`
	LedgerBalance    float64          `json:"ledgerBalance"`
	OverdueDays      int              `json:"overdueDays"`
	ReferenceBillNo  string           `json:"referenceBillNo"`
	LastBillDate     string           `json:"lastBillDate"`
	MerchantUPIID    string           `json:"merchantUpiId"`
	MerchantName     string           `json:"merchantName"`
	RecommendedTier  int              `json:"recommendedTier"`
	Tiers            []UdhariTierCopy `json:"tiers"`
}

// StockLookupResult represents the countertop stock and party-rate lookup output.
type StockLookupResult struct {
	Product          Product            `json:"product"`
	StockStatus      string             `json:"stockStatus"` // "HEALTHY" | "LOW_STOCK" | "CRITICAL"
	Party            *Party             `json:"party,omitempty"`
	LastPartyRate    *RateHistoryEntry  `json:"lastPartyRate,omitempty"`
	PartyRateHistory []RateHistoryEntry `json:"partyRateHistory"`
	RecentMarketLog  []RateHistoryEntry `json:"recentMarketLog"`
	RateDeltaAmount  float64            `json:"rateDeltaAmount"`
	RateDeltaPct     float64            `json:"rateDeltaPct"`
	VoiceAnswer      string             `json:"voiceAnswer"`
	HindiVoiceAnswer string             `json:"hindiVoiceAnswer"`
}

// ExtractedEntity highlights tokens extracted from Hinglish speech.
type ExtractedEntity struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Kind  string `json:"kind"` // "party" | "item" | "gst" | "challan" | "amount" | "intent"
}

// VoiceTelemetry describes ASR cleanup and NLU execution metadata.
type VoiceTelemetry struct {
	EngineMode         string            `json:"engineMode"`
	RawTranscript      string            `json:"rawTranscript"`
	CleanedTranscript  string            `json:"cleanedTranscript"`
	NoiseSuppressed    bool              `json:"noiseSuppressed"`
	FillersRemoved     []string          `json:"fillersRemoved"`
	LatencyMs          int64             `json:"latencyMs"`
	Confidence         float64           `json:"confidence"`
	DetectedLanguage   string            `json:"detectedLanguage"`
	ExtractedEntities  []ExtractedEntity `json:"extractedEntities"`
	ManualFieldsSaved  int               `json:"manualFieldsSaved"`
	EstimatedTimeSaved string            `json:"estimatedTimeSaved"`
}

// VoiceProcessRequest is sent by the frontend Voice Command Bar.
type VoiceProcessRequest struct {
	Transcript     string  `json:"transcript"`
	DiscountPct    float64 `json:"discountPct,omitempty"`
	SimulateNoise  bool    `json:"simulateNoise,omitempty"`
	PreferredLang  string  `json:"preferredLang,omitempty"`
	RequestedParty string  `json:"requestedParty,omitempty"`
}

// VoiceProcessResponse returns the classified intent and workflow payload.
type VoiceProcessResponse struct {
	Intent        string                 `json:"intent"` // "GST_INVOICE" | "UDHARI_REMINDER" | "STOCK_RATE_LOOKUP"
	Summary       string                 `json:"summary"`
	HindiSummary  string                 `json:"hindiSummary"`
	Telemetry     VoiceTelemetry         `json:"telemetry"`
	Invoice       *Invoice               `json:"invoice,omitempty"`
	Udhari        *UdhariReminderPayload `json:"udhari,omitempty"`
	StockLookup   *StockLookupResult     `json:"stockLookup,omitempty"`
	SuggestedNext []string               `json:"suggestedNext"`
}

// TranscribeRequest simulates or proxies audio transcription via Wispr/OpenAI/Sarvam.
type TranscribeRequest struct {
	PresetID       string `json:"presetId,omitempty"`
	RawAudioHint   string `json:"rawAudioHint,omitempty"`
	AudioBase64    string `json:"audioBase64,omitempty"`
	MimeType       string `json:"mimeType,omitempty"`
	SimulateMandi  bool   `json:"simulateMandi,omitempty"`
}

// TranscribeResponse returns the cleaned Hinglish transcript and ASR metadata.
type TranscribeResponse struct {
	Transcript        string   `json:"transcript"`
	RawNoisySpeech    string   `json:"rawNoisySpeech"`
	Provider          string   `json:"provider"`
	NoiseSuppressed   bool     `json:"noiseSuppressed"`
	FillersStripped   []string `json:"fillersStripped"`
	LatencyMs         int64    `json:"latencyMs"`
	ZeroSecretKeyMode bool     `json:"zeroSecretKeyMode"`
}

// ActivityLog records recent voice actions for the dashboard timeline.
type ActivityLog struct {
	ID          string `json:"id"`
	Timestamp   string `json:"timestamp"`
	Intent      string `json:"intent"`
	Title       string `json:"title"`
	Detail      string `json:"detail"`
	AmountLabel string `json:"amountLabel"`
}

// VoicePreset defines a one-click hackathon demo prompt.
type VoicePreset struct {
	ID            string `json:"id"`
	WorkflowTag   string `json:"workflowTag"`
	Title         string `json:"title"`
	HindiTitle    string `json:"hindiTitle"`
	Transcript    string `json:"transcript"`
	NoisyVariant  string `json:"noisyVariant"`
	ExpectedFocus string `json:"expectedFocus"`
}

// DashboardStats summarizes MSME livelihood impact metrics.
type DashboardStats struct {
	TotalOverdueUdhari   float64 `json:"totalOverdueUdhari"`
	RecoveredToday       float64 `json:"recoveredToday"`
	InvoicesGenerated    int     `json:"invoicesGenerated"`
	ChallansIssued       int     `json:"challansIssued"`
	LowStockCount        int     `json:"lowStockCount"`
	MinutesSavedToday    int     `json:"minutesSavedToday"`
	ManualFieldsBypassed int     `json:"manualFieldsBypassed"`
	ParchisDigitized     int     `json:"parchisDigitized"`
}

// DashboardSnapshot powers the initial UI hydration.
type DashboardSnapshot struct {
	Merchant        MerchantProfile `json:"merchant"`
	EngineMode      string          `json:"engineMode"`
	ZeroKeyMode     bool            `json:"zeroKeyMode"`
	CloudConfigured map[string]bool `json:"cloudConfigured"`
	Stats           DashboardStats  `json:"stats"`
	Presets         []VoicePreset   `json:"presets"`
	Parties         []Party         `json:"parties"`
	Inventory       []Product       `json:"inventory"`
	Invoices        []Invoice       `json:"invoices"`
	RateHistory     []RateHistoryEntry `json:"rateHistory"`
	Activities      []ActivityLog   `json:"activities"`
}

// UdhariSettleRequest records payment received against a party's overdue balance.
type UdhariSettleRequest struct {
	PartyID string  `json:"partyId"`
	Amount  float64 `json:"amount"`
	Mode    string  `json:"mode"` // "UPI" | "CASH" | "NEFT"
	RefNote string  `json:"refNote"`
}

// UdhariReminderRequest regenerates a reminder payload with custom amount/discount.
type UdhariReminderRequest struct {
	PartyID     string  `json:"partyId"`
	Amount      float64 `json:"amount"`
	DiscountPct float64 `json:"discountPct"`
	Tier        int     `json:"tier"`
	MarkSent    bool    `json:"markSent"`
}
