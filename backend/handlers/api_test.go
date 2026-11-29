package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"vyaparvoice/data"
	"vyaparvoice/models"
	"vyaparvoice/nlu"
	"vyaparvoice/relay"
)

func TestAPI_VoiceSaveAndSettleFlow(t *testing.T) {
	store := data.NewStore()
	engine := nlu.NewEngine(store)
	cfg := relay.DetectConfig()
	srv := NewServer(store, engine, cfg)
	router := srv.Router()

	// 1. Health endpoint
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health returned %d", rec.Code)
	}

	// 2. Process voice prompt for invoice
	body, _ := json.Marshal(models.VoiceProcessRequest{
		Transcript: "Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan.",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/voice/process", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("voice process returned %d", rec.Code)
	}

	var voiceResp models.VoiceProcessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &voiceResp); err != nil {
		t.Fatalf("decode voice response: %v", err)
	}

	// 3. Save invoice and verify godown stock decrements (Fortune Oil 142 -> 117)
	invBody, _ := json.Marshal(voiceResp.Invoice)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/invoices", bytes.NewReader(invBody))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create invoice returned %d: %s", rec.Code, rec.Body.String())
	}

	oil, ok := store.FindProductByID("prod-fortune-oil")
	if !ok || oil.StockQty != 117 {
		t.Fatalf("expected Fortune Oil stock 117 after 25 ctn deduction, got %.0f", oil.StockQty)
	}

	// 4. Settle Sharma ji udhari
	settleBody, _ := json.Marshal(models.UdhariSettleRequest{
		PartyID: "party-sharma",
		Amount:  35000,
		Mode:    "UPI",
		RefNote: "UPI QR instant clear",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/udhari/settle", bytes.NewReader(settleBody))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("settle udhari returned %d", rec.Code)
	}

	sharma, _ := store.FindPartyByID("party-sharma")
	if sharma.Outstanding != 0 {
		t.Fatalf("expected Sharma ji outstanding 0 after settle, got %.2f", sharma.Outstanding)
	}
}
