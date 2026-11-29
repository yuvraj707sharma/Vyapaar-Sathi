package handlers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"vyaparvoice/data"
	"vyaparvoice/models"
	"vyaparvoice/nlu"
	"vyaparvoice/relay"
)

// Server wires HTTP routes to the MSME store and Hinglish NLU engine.
type Server struct {
	store  *data.Store
	engine *nlu.Engine
	cfg    relay.Config
}

// NewServer constructs an API handler server.
func NewServer(store *data.Store, engine *nlu.Engine, cfg relay.Config) *Server {
	return &Server{
		store:  store,
		engine: engine,
		cfg:    cfg,
	}
}

// Router builds the Go 1.23+ net/http ServeMux wrapped with CORS.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/dashboard", s.handleDashboard)
	mux.HandleFunc("POST /api/v1/voice/process", s.handleVoiceProcess)
	mux.HandleFunc("POST /api/v1/voice/transcribe", s.handleVoiceTranscribe)
	mux.HandleFunc("GET /api/v1/invoices", s.handleListInvoices)
	mux.HandleFunc("POST /api/v1/invoices", s.handleCreateInvoice)
	mux.HandleFunc("POST /api/v1/udhari/reminder", s.handleUdhariReminder)
	mux.HandleFunc("POST /api/v1/udhari/settle", s.handleUdhariSettle)
	mux.HandleFunc("GET /api/v1/inventory", s.handleInventory)
	mux.HandleFunc("GET /api/v1/parties", s.handleParties)
	mux.HandleFunc("POST /api/v1/demo/reset", s.handleDemoReset)
	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"service":         "vyaparvoice-backend",
		"engineMode":      s.cfg.EffectiveMode,
		"zeroSecretKey":   s.cfg.ZeroSecretKey,
		"cloudConfigured": s.cfg.CloudConfiguredMap(),
		"merchant":        s.store.Merchant().Name,
		"timestamp":       time.Now().Format(time.RFC3339),
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	snap := s.store.Snapshot(s.cfg.EffectiveMode, s.cfg.ZeroSecretKey, s.cfg.CloudConfiguredMap())
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleVoiceProcess(w http.ResponseWriter, r *http.Request) {
	var req models.VoiceProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	mode := s.cfg.EffectiveMode
	if strings.TrimSpace(req.Transcript) != "" && s.cfg.OpenAIConfigured && s.cfg.RequestedMode != "mock" {
		cleanedViaCloud, usedMode := relay.NormalizeHinglishViaOpenAI(r.Context(), s.cfg, req.Transcript)
		req.Transcript = cleanedViaCloud
		mode = usedMode
	}

	resp := s.engine.Process(req, mode)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVoiceTranscribe(w http.ResponseWriter, r *http.Request) {
	var req models.TranscribeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	presets := s.store.Presets()
	chosen := presets[0]
	for _, p := range presets {
		if p.ID == req.PresetID {
			chosen = p
			break
		}
	}

	rawNoisy := chosen.NoisyVariant
	if strings.TrimSpace(req.RawAudioHint) != "" {
		rawNoisy = req.RawAudioHint
	}

	cleaned, stripped := nlu.CleanTranscript(rawNoisy)
	if req.PresetID != "" && strings.TrimSpace(req.RawAudioHint) == "" && !req.SimulateMandi {
		cleaned = chosen.Transcript
	}

	provider := "VyaparVoice Zero-Key Hinglish ASR Simulator"
	if s.cfg.WisprConfigured {
		provider = "Wispr Flow Relay (Ready)"
	} else if s.cfg.SarvamConfigured {
		provider = "Sarvam Vernacular Relay (Ready)"
	}

	writeJSON(w, http.StatusOK, models.TranscribeResponse{
		Transcript:        cleaned,
		RawNoisySpeech:    rawNoisy,
		Provider:          provider,
		NoiseSuppressed:   true,
		FillersStripped:   stripped,
		LatencyMs:         42,
		ZeroSecretKeyMode: s.cfg.ZeroSecretKey,
	})
}

func (s *Server) handleListInvoices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"invoices": s.store.Invoices(),
	})
}

func (s *Server) handleCreateInvoice(w http.ResponseWriter, r *http.Request) {
	var inv models.Invoice
	if err := json.NewDecoder(r.Body).Decode(&inv); err != nil {
		writeError(w, http.StatusBadRequest, "invalid invoice JSON")
		return
	}
	if len(inv.Items) == 0 {
		writeError(w, http.StatusBadRequest, "invoice must contain at least one item")
		return
	}

	merchant := s.store.Merchant()
	party, ok := s.store.FindPartyByID(inv.PartyID)
	if !ok {
		party = models.Party{
			ID:        inv.PartyID,
			Name:      inv.PartyName,
			Phone:     inv.PartyPhone,
			GSTIN:     inv.PartyGSTIN,
			State:     inv.PartyState,
			StateCode: inv.PartyStateCode,
		}
	}
	if inv.SupplyType == "" {
		inv.SupplyType = "INTRA_STATE"
		if party.StateCode != "" && merchant.StateCode != "" && party.StateCode != merchant.StateCode {
			inv.SupplyType = "INTER_STATE"
		}
	}

	var subTotal, totalCGST, totalSGST, totalIGST, exactTotal float64
	totalPkgs := 0
	for i := range inv.Items {
		it := &inv.Items[i]
		it.TaxableValue = math.Round(it.Quantity*it.Rate*100) / 100
		tax := math.Round(it.TaxableValue*it.GSTRate) / 100
		if inv.SupplyType == "INTER_STATE" {
			it.IGSTAmount = tax
			it.CGSTAmount = 0
			it.SGSTAmount = 0
		} else {
			it.CGSTAmount = math.Round((tax/2.0)*100) / 100
			it.SGSTAmount = math.Round((tax-it.CGSTAmount)*100) / 100
			it.IGSTAmount = 0
		}
		it.TotalAmount = math.Round((it.TaxableValue+it.CGSTAmount+it.SGSTAmount+it.IGSTAmount)*100) / 100
		subTotal += it.TaxableValue
		totalCGST += it.CGSTAmount
		totalSGST += it.SGSTAmount
		totalIGST += it.IGSTAmount
		exactTotal += it.TotalAmount
		totalPkgs += int(math.Ceil(it.Quantity))
	}

	inv.SubTotal = math.Round(subTotal*100) / 100
	inv.TotalCGST = math.Round(totalCGST*100) / 100
	inv.TotalSGST = math.Round(totalSGST*100) / 100
	inv.TotalIGST = math.Round(totalIGST*100) / 100
	inv.TotalTax = math.Round((inv.TotalCGST+inv.TotalSGST+inv.TotalIGST)*100) / 100
	inv.GrandTotal = math.Round(exactTotal)
	inv.RoundOff = math.Round((inv.GrandTotal-exactTotal)*100) / 100
	inv.AmountInWords = nlu.IndianNumberToWords(int64(inv.GrandTotal)) + " Rupees Only"

	if inv.WithChallan && inv.Challan == nil {
		_, dcNo := s.store.NextSequenceNumbers()
		inv.Challan = &models.DeliveryChallan{
			ChallanNo:    dcNo,
			ChallanDate:  time.Now().Format("02 Jan 2006"),
			VehicleNo:    "RJ-14-GC-5190",
			Transporter:  "Mandi Express Tempo",
			DispatchFrom: merchant.Address,
			DeliveryTo:   inv.PartyName,
			Packages:     totalPkgs,
			Status:       "DISPATCHED",
		}
	} else if inv.WithChallan && inv.Challan != nil {
		inv.Challan.Packages = totalPkgs
	}

	saved := s.store.SaveInvoice(inv)
	challanNo := ""
	if saved.Challan != nil {
		challanNo = saved.Challan.ChallanNo
	}
	saved.UPIDeepLink = nlu.BuildUPILink(merchant.UPIID, merchant.Name, saved.GrandTotal, "Bill "+saved.InvoiceNo)
	saved.WhatsAppShareText = nlu.BuildInvoiceWhatsAppText(merchant, party, saved.InvoiceNo, saved.Items, saved.GrandTotal, saved.WithChallan, challanNo, saved.UPIDeepLink)
	saved.WhatsAppShareLink = nlu.BuildWhatsAppURL(party.Phone, saved.WhatsAppShareText)

	writeJSON(w, http.StatusCreated, map[string]any{
		"invoice":   saved,
		"inventory": s.store.Inventory(),
		"stats":     s.store.Snapshot(s.cfg.EffectiveMode, s.cfg.ZeroSecretKey, s.cfg.CloudConfiguredMap()).Stats,
	})
}

func (s *Server) handleUdhariReminder(w http.ResponseWriter, r *http.Request) {
	var req models.UdhariReminderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid udhari request")
		return
	}

	party, ok := s.store.FindPartyByID(req.PartyID)
	if !ok {
		party = s.store.Parties()[1]
	}

	amount := req.Amount
	if amount <= 0 {
		amount = party.Outstanding
	}
	if amount <= 0 {
		amount = 35000
	}

	payload := s.engine.GenerateUdhariPayload(party, amount, req.DiscountPct)
	if req.MarkSent {
		tierLabel := fmt.Sprintf("Tier %d", req.Tier)
		if req.Tier < 1 || req.Tier > 3 {
			tierLabel = "Tier 1"
		}
		s.store.LogActivity(
			"UDHARI_REMINDER",
			fmt.Sprintf("Sent %s Reminder (%s)", tierLabel, party.Name),
			fmt.Sprintf("WhatsApp + UPI QR dispatched for ₹%s", nlu.FormatINR(amount)),
			"₹"+nlu.FormatINR(amount),
		)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"udhari":     payload,
		"activities": s.store.Snapshot(s.cfg.EffectiveMode, s.cfg.ZeroSecretKey, s.cfg.CloudConfiguredMap()).Activities,
	})
}

func (s *Server) handleUdhariSettle(w http.ResponseWriter, r *http.Request) {
	var req models.UdhariSettleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid settle payload")
		return
	}
	party, ok := s.store.SettleUdhari(req.PartyID, req.Amount, req.Mode, req.RefNote)
	if !ok {
		writeError(w, http.StatusNotFound, "party not found")
		return
	}

	snap := s.store.Snapshot(s.cfg.EffectiveMode, s.cfg.ZeroSecretKey, s.cfg.CloudConfiguredMap())
	writeJSON(w, http.StatusOK, map[string]any{
		"party":      party,
		"parties":    snap.Parties,
		"stats":      snap.Stats,
		"activities": snap.Activities,
	})
}

func (s *Server) handleInventory(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	partyQ := strings.TrimSpace(r.URL.Query().Get("party"))

	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"inventory":   s.store.Inventory(),
			"rateHistory": s.store.RateHistory(),
		})
		return
	}

	combined := q
	if partyQ != "" {
		combined += " " + partyQ
	}
	resp := s.engine.Process(models.VoiceProcessRequest{Transcript: "stock aur rate " + combined}, s.cfg.EffectiveMode)
	writeJSON(w, http.StatusOK, map[string]any{
		"lookup":    resp.StockLookup,
		"inventory": s.store.Inventory(),
	})
}

func (s *Server) handleParties(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"parties": s.store.Parties(),
	})
}

func (s *Server) handleDemoReset(w http.ResponseWriter, r *http.Request) {
	s.store.Reset()
	snap := s.store.Snapshot(s.cfg.EffectiveMode, s.cfg.ZeroSecretKey, s.cfg.CloudConfiguredMap())
	writeJSON(w, http.StatusOK, snap)
}
