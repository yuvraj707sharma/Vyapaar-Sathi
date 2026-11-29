package nlu

import (
	"strings"
	"testing"

	"vyaparvoice/data"
	"vyaparvoice/models"
)

func TestCoreWorkflow1_OneBreathGSTInvoice(t *testing.T) {
	store := data.NewStore()
	engine := NewEngine(store)

	prompt := "Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."
	resp := engine.Process(models.VoiceProcessRequest{Transcript: prompt}, "zero-key-local-hinglish")

	if resp.Intent != "GST_INVOICE" {
		t.Fatalf("expected intent GST_INVOICE, got %s", resp.Intent)
	}
	if resp.Invoice == nil {
		t.Fatalf("expected non-nil Invoice")
	}
	if resp.Invoice.PartyName != "Ramesh Traders" {
		t.Fatalf("expected Ramesh Traders, got %s", resp.Invoice.PartyName)
	}
	if len(resp.Invoice.Items) != 2 {
		t.Fatalf("expected 2 line items, got %d", len(resp.Invoice.Items))
	}
	if !resp.Invoice.WithChallan || resp.Invoice.Challan == nil {
		t.Fatalf("expected delivery challan to be attached")
	}
	if resp.Invoice.Items[0].HSNCode != "1512" || resp.Invoice.Items[1].HSNCode != "1006" {
		t.Fatalf("unexpected HSN codes: %s, %s", resp.Invoice.Items[0].HSNCode, resp.Invoice.Items[1].HSNCode)
	}
	if resp.Invoice.Items[0].Quantity != 25 || resp.Invoice.Items[1].Quantity != 10 {
		t.Fatalf("unexpected quantities: %.0f, %.0f", resp.Invoice.Items[0].Quantity, resp.Invoice.Items[1].Quantity)
	}
	if resp.Invoice.TotalCGST <= 0 || resp.Invoice.TotalSGST <= 0 {
		t.Fatalf("expected intra-state CGST and SGST > 0, got CGST=%.2f SGST=%.2f", resp.Invoice.TotalCGST, resp.Invoice.TotalSGST)
	}
	if !strings.HasPrefix(resp.Invoice.WhatsAppShareLink, "https://wa.me/") {
		t.Fatalf("expected valid wa.me share link, got %s", resp.Invoice.WhatsAppShareLink)
	}
}

func TestCoreWorkflow2_CulturallyCalibratedUdhari(t *testing.T) {
	store := data.NewStore()
	engine := NewEngine(store)

	prompt := "Sharma ji ka 35,000 baki hai, unhe polite payment reminder draft karo with UPI QR."
	resp := engine.Process(models.VoiceProcessRequest{Transcript: prompt}, "zero-key-local-hinglish")

	if resp.Intent != "UDHARI_REMINDER" {
		t.Fatalf("expected intent UDHARI_REMINDER, got %s", resp.Intent)
	}
	if resp.Udhari == nil {
		t.Fatalf("expected non-nil Udhari payload")
	}
	if resp.Udhari.OriginalAmount != 35000 {
		t.Fatalf("expected amount 35000, got %.2f", resp.Udhari.OriginalAmount)
	}
	if len(resp.Udhari.Tiers) != 3 {
		t.Fatalf("expected 3 cultural tiers, got %d", len(resp.Udhari.Tiers))
	}
	if !strings.Contains(resp.Udhari.Tiers[0].Message, "Pranam") {
		t.Fatalf("expected Polite Pranam copy in Tier 1")
	}
	if resp.Udhari.Tiers[1].PayableAmount >= 35000 {
		t.Fatalf("expected discounted amount in Tier 2, got %.2f", resp.Udhari.Tiers[1].PayableAmount)
	}
	if !strings.HasPrefix(resp.Udhari.Tiers[0].UPIDeepLink, "upi://pay?") {
		t.Fatalf("expected valid UPI deep link, got %s", resp.Udhari.Tiers[0].UPIDeepLink)
	}
}

func TestCoreWorkflow3_CountertopStockAndLastRate(t *testing.T) {
	store := data.NewStore()
	engine := NewEngine(store)

	prompt := "Asian Paints 20 litre ka stock aur last rate Verma ji ka?"
	resp := engine.Process(models.VoiceProcessRequest{Transcript: prompt}, "zero-key-local-hinglish")

	if resp.Intent != "STOCK_RATE_LOOKUP" {
		t.Fatalf("expected intent STOCK_RATE_LOOKUP, got %s", resp.Intent)
	}
	if resp.StockLookup == nil {
		t.Fatalf("expected non-nil StockLookup")
	}
	if resp.StockLookup.Product.HSNCode != "3209" {
		t.Fatalf("expected Asian Paints HSN 3209, got %s", resp.StockLookup.Product.HSNCode)
	}
	if resp.StockLookup.LastPartyRate == nil || resp.StockLookup.LastPartyRate.Rate != 4420 {
		t.Fatalf("expected Verma ji last rate 4420, got %+v", resp.StockLookup.LastPartyRate)
	}
}

func TestInterStateIGSTAndNoiseCleaning(t *testing.T) {
	store := data.NewStore()
	engine := NewEngine(store)

	prompt := "Arre bhaiya matlab Agarwal Supermart ko pachhis carton Surf Excel ka bill banao."
	resp := engine.Process(models.VoiceProcessRequest{Transcript: prompt}, "zero-key-local-hinglish")

	if resp.Intent != "GST_INVOICE" || resp.Invoice == nil {
		t.Fatalf("expected GST_INVOICE, got %s", resp.Intent)
	}
	if resp.Invoice.SupplyType != "INTER_STATE" {
		t.Fatalf("expected INTER_STATE supply for Delhi party, got %s", resp.Invoice.SupplyType)
	}
	if resp.Invoice.TotalIGST <= 0 || resp.Invoice.TotalCGST != 0 {
		t.Fatalf("expected IGST > 0 and CGST = 0, got IGST=%.2f CGST=%.2f", resp.Invoice.TotalIGST, resp.Invoice.TotalCGST)
	}
	if resp.Invoice.Items[0].Quantity != 25 {
		t.Fatalf("expected Hinglish word pachhis -> 25, got %.0f", resp.Invoice.Items[0].Quantity)
	}
	if !resp.Telemetry.NoiseSuppressed {
		t.Fatalf("expected filler words to be flagged as suppressed")
	}
}
