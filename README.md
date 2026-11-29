# VyaparVoice (व्यापारवॉइस) — The Voice-First OS for Indian MSMEs

> **Wispr Flow Hackathon Submission · Theme: Livelihoods & Small Business**

**VyaparVoice** empowers **63 million Indian MSME owners, kirana wholesalers, and distributors** to run GST billing, *udhari* (credit) collection, and godown inventory lookups using natural, one-breath **Hinglish voice commands**—eliminating 3 hours/day of manual form typing and 15 hours/week of awkward WhatsApp payment chasing against India's **₹10.7 Lakh Crore** overdue MSME payment crisis.

---

## Quick Start (Zero-Secret-Key Docker Startup)

No API keys are required. The app starts cleanly out of the box with a complete interactive B2B dashboard, deterministic Hinglish NLU engine, simulated Wispr-style voice presets, live Web Speech API mic support, and scannable UPI QR generation.

```bash
docker compose up --build
```

Then open **[http://localhost:3000](http://localhost:3000)** in your browser.

- **Frontend (Next.js 15 + React + Tailwind):** `http://localhost:3000`
- **Backend / Voice Relay (Go 1.23+):** `http://localhost:8080` (proxied seamlessly via `/api/*`)
- **Health Check:** `http://localhost:3000/api/health` or `http://localhost:8080/health`

### Optional Environment Configuration
Copy `.env.example` to `.env` only if you want to customize the merchant profile or connect optional cloud ASR/LLM keys (`WISPR_FLOW_API_KEY`, `OPENAI_API_KEY`, `SARVAM_API_KEY`). If keys are omitted, `VOICE_ENGINE_MODE=hybrid` runs entirely locally with zero failures.

---

## 3 Core Prototype Workflows

### 1. One-Breath GST Invoicing & Delivery Challan
- **Spoken Hinglish Prompt:**  
  `"Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."`
- **What Happens:**
  - Strips mandi background fillers (when noise simulation is enabled) and detects **Ramesh Traders** (`GSTIN 08AABCR4412N1Z5`).
  - Resolves items to **HSN 1512** (Fortune Refined Soyabean Oil) and **HSN 1006** (Basmati Rice), computes intra-state **CGST + SGST** (or **IGST** for inter-state parties like Delhi's Agarwal Supermart), and renders an editable live invoice table.
  - Generates **Delivery Challan (`DC-2026-...`)** with package count & tempo dispatch metadata.
  - Clicking **Save Pakka Bill & Update Godown** commits the bill, deducts godown stock live, and generates a ready-to-share **WhatsApp GST bill (`wa.me`)** + **Print/PDF** view.

### 2. Culturally Calibrated *Udhari* (Payment Recovery) Engine
- **Spoken Hinglish Prompt:**  
  `"Sharma ji ka 35,000 baki hai, unhe polite payment reminder draft karo with UPI QR."`
- **What Happens:**
  - Pulls **Sharma Kirana & General Store** (`22 days overdue`, `Ref #VV-2026-1042`).
  - Generates **3 culturally calibrated Hinglish tones**:
    1. **Tier 1 — Polite Pranam:** Relationship-first warm check-in (`Pranam Sharma ji...`).
    2. **Tier 2 — Cash Discount Incentive:** Interactive `1% / 1.5% / 2% / 3%` discount selector that updates both Hinglish copy and the **scannable NPCI UPI QR code** in real time (e.g., ₹35,000 → **₹34,300** at 2% CD).
    3. **Tier 3 — Pre-Dispatch Clearance:** Firm yet respectful gate-pass hold notice before next dispatch.
  - Includes one-click **WhatsApp Share**, **Copy Draft**, and **Mark Payment Received** (updates overdue KPIs live).

### 3. Countertop Quick Stock & Rate Lookup
- **Spoken Hinglish Prompt:**  
  `"Asian Paints 20 litre ka stock aur last rate Verma ji ka?"`
- **What Happens:**
  - Instantly returns godown bay (**Rack C-11**), live available buckets (**24 Buckets**), reorder threshold, HSN `3209`, and standard vs MRP rate.
  - Surfaces **Verma Hardware & Paints'** historical rate (`₹4,420/bucket` on `14 Nov 2026`, `-₹230` below list) with full transaction history and a 1-click **"Bill Verma @ ₹4,420"** button.

---

## Architecture & Project Structure

```text
Vyapaar-Sathi/
├── docker-compose.yml               # Single-command startup on :3000 & :8080
├── .env.example                     # Zero-secret-key safe placeholder variables
├── backend/                         # Go 1.23+ Voice Relay & Hinglish NLU Engine
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go                      # HTTP server + -healthcheck flag
│   ├── models/types.go              # Domain schemas (Invoice, Udhari, Inventory, Telemetry)
│   ├── data/store.go                # Thread-safe seeded MSME store & atomic stock deduction
│   ├── nlu/parser.go                # Deterministic Hinglish parser, GST/INR/Words engine
│   ├── nlu/parser_test.go           # Unit tests for all 3 workflows + IGST + noise cleanup
│   ├── relay/cloud.go               # Optional Wispr/OpenAI/Sarvam hybrid relay w/ fallback
│   └── handlers/
│       ├── api.go                   # REST API endpoints + CORS
│       └── api_test.go              # End-to-end API & ledger mutation tests
├── frontend/                        # Next.js 15 + React 19 + Tailwind CSS
│   ├── Dockerfile
│   ├── next.config.ts               # Standalone production build
│   └── src/
│       ├── app/api/[...path]/route.ts  # Runtime reverse proxy to Go backend
│       ├── components/
│       │   ├── VyaparDashboard.tsx     # Bilingual (EN | हिं) 4-tab MSME cockpit
│       │   ├── VoiceCommandBar.tsx     # Wispr-style mic, waveform, presets & telemetry
│       │   ├── GstInvoicePanel.tsx     # Editable GST invoice + Delivery Challan + Print
│       │   ├── UdhariRecoveryPanel.tsx # 3-tier cultural recovery + Cash Discount control
│       │   ├── UpiQrCard.tsx           # Real scannable NPCI UPI QR generator
│       │   └── StockLookupPanel.tsx    # Godown stock + party rate memory card
│       ├── lib/i18n.ts                 # English & Hindi Devanagari dictionary + INR formatter
│       └── types/vyapar.ts
└── docs/
    ├── DEMO_VIDEO_SCRIPT.md         # Timed 3-minute hackathon demo script
    └── PITCH_DECK.md                # Full 10-slide pitch deck (crisis, TAM, AI COGS, GTM)
```

---

## Local Development (Without Docker)

### 1. Run Go Backend (`:8080`)
```bash
cd backend
go test ./...
go run ./main.go
```

### 2. Run Next.js Frontend (`:3000`)
```bash
cd frontend
npm install
npm run dev
```

---

## Key Deliverables Included
- **Dockerized Full-Stack App:** [`docker-compose.yml`](docker-compose.yml)
- **3-Minute Demo Video Script:** [`docs/DEMO_VIDEO_SCRIPT.md`](docs/DEMO_VIDEO_SCRIPT.md)
- **Investor & Hackathon Pitch Deck:** [`docs/PITCH_DECK.md`](docs/PITCH_DECK.md)
