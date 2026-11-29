# VyaparVoice — Hackathon Pitch Deck

**Tagline:** *The Voice-First Operating System for 63 Million Indian MSMEs*  
**Theme:** Livelihoods & Small Business (Wispr Flow Hackathon)

---

## Slide 1: Cover — VyaparVoice (व्यापारवॉइस)
- **One-Liner:** Turn a single breath of noisy Hinglish shop-counter speech into GST-compliant tax invoices, culturally calibrated *udhari* recovery with UPI QR, and instant godown + party rate intelligence.
- **Built For:** Kirana wholesalers, hardware & paint dealers, mandi traders, and FMCG distributors across Tier-1, Tier-2, and Tier-3 India.

---

## Slide 2: The Real Indian MSME Problem
Indian small businesses are the backbone of livelihoods—yet run on broken manual workflows:
1. **3 Hours/Day Lost to Manual GST Data Entry:** Merchants type 20+ fields per bill (Party GSTIN, HSN codes, CGST/SGST vs IGST slabs, units, challans) in keyboard-centric software designed for CAs, not busy shopkeepers.
2. **Margin Leakage via Handwritten *Parchis*:** High-velocity counter sales get scribbled on paper slips (*kachhi parchi*), causing forgotten line items, misquoted party rates, and unrecorded godown stock drops.
3. **The ₹10.7 Lakh Crore *Udhari* Crisis:** Delayed B2B payments trap **₹10.7 Lakh Crore** of MSME working capital (per MSME Samadhaan / GAME-Dun & Bradstreet estimates). Shopkeepers waste **15 hours/week** awkwardly writing and chasing WhatsApp payment follow-ups because blunt reminders damage decades-old *vyaparik* relationships.

---

## Slide 3: Why Existing Tools Fail at the Shop Counter
| Dimension | Legacy Desktop ERP (Tally / Busy) | Mobile Khata Apps | **VyaparVoice** |
| :--- | :--- | :--- | :--- |
| **Input Modality** | 20+ keyboard clicks per invoice | Manual tap-heavy forms | **One-breath Hinglish Voice** |
| **Language Reality** | English accounting jargon | Basic Hindi labels | **Code-mixed Hinglish + Devanagari** |
| **Udhari Recovery** | Robotic overdue SMS | Generic payment link | **3-Tier Culturally Calibrated Copy + Dynamic Cash-Discount UPI QR** |
| **Countertop Memory** | Buried 4 menus deep | None | **Instant Voice Stock + Party Historical Rate Delta** |

---

## Slide 4: Product Solution — Three Core Workflows
1. **One-Breath GST Invoicing & Delivery Challan:**
   - *Spoken:* `"Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."`
   - *Output:* Cleans mandi noise, extracts party GSTIN & supply state, resolves HSN `1512` & `1006`, splits CGST/SGST (or IGST inter-state), attaches Delivery Challan `DC-2026-...`, deducts godown stock, and creates a WhatsApp shareable bill.
2. **Culturally Calibrated Udhari Recovery Engine:**
   - *Spoken:* `"Sharma ji ka 35,000 baki hai, unhe polite payment reminder draft karo with UPI QR."`
   - *Output:* Generates **Tier 1 (Polite Pranam)**, **Tier 2 (Cash Discount Incentive — live recalculates QR from ₹35,000 to ₹34,300 at 2% CD)**, and **Tier 3 (Pre-Dispatch Clearance)** with scannable BHIM/UPI QR & WhatsApp deep-links.
3. **Countertop Quick Stock & Rate Lookup:**
   - *Spoken:* `"Asian Paints 20 litre ka stock aur last rate Verma ji ka?"`
   - *Output:* Returns Rack `C-11` stock (`24 Buckets`), standard rate vs MRP, and Verma Hardware's last negotiated rate (`₹4,420` on `14 Nov 2026`, `-₹230` vs list) with 1-click re-billing.

---

## Slide 5: Market Sizing (India MSME Opportunity)
- **TAM (Total Addressable Market):** **63.4 Million MSMEs** in India contributing ~30% of GDP. At ₹3,600/year (~$43/yr) SaaS equivalent, TAM = **₹22,800 Crore (~$2.7B/yr)** in core business software + embedded fintech value.
- **SAM (Serviceable Addressable Market):** **~14.2 Million GST-registered & active B2B/semi-wholesale traders** using WhatsApp + UPI daily on smartphones → **₹5,100 Crore (~$610M/yr)**.
- **SOM (Serviceable Obtainable Market — 36 Months):** Capturing **2.5% of active GST traders (~350,000 merchants)** at ₹299/month ARPU (+ embedded UPI/credit facilitation) → **₹125+ Crore ARR (~$15M ARR)**.

---

## Slide 6: Technical Architecture (Built for Speed & Resilience)
- **Frontend:** Next.js 15 + React 19 + TypeScript + Tailwind CSS — Clean Indian B2B bilingual (`EN | हिं`) workstation, Web Speech API (`en-IN` / `hi-IN`) capture, live scannable UPI QR renderer, and print-ready GST invoices.
- **Backend / Voice Relay (Go):** High-concurrency Go service handling:
  - **Hybrid Hinglish Voice Pipeline:** Optional relay to Wispr Flow / Sarvam / OpenAI when API keys exist, backed by a **deterministic sub-20ms local Hinglish NLU Engine** so **zero secret keys** are required to boot and run cleanly in low-connectivity mandi environments.
  - **Atomic Ledger State:** Invoice commit atomically deducts godown stock, appends party-specific rate memory, updates overdue balances, and builds NPCI `upi://pay` + `wa.me` links.

---

## Slide 7: AI Cost Modeling & Unit Economics
Why voice AI fails for Indian MSMEs if every command hits a heavy frontier LLM—and how **VyaparVoice solves it**:

| Cost Component (Per Active Merchant / Month) | Naive Cloud-Only LLM | **VyaparVoice Hybrid Cascade** |
| :--- | :--- | :--- |
| Monthly Voice Actions / Merchant (~450 cmds, ~120 mins audio) | ₹145 (Whisper + GPT-4o every turn) | **₹11.50** (85% resolved by local/lightweight Hinglish NLU + Wispr/Sarvam ASR for long-tail 15%) |
| WhatsApp / UPI QR Generation | ₹25 (WABA templates) | **₹0** (Native `wa.me` deep-link + client QR; optional WABA for automated batch) |
| Cloud Infra (Go relay + DB per tenant) | ₹18 | **₹4.50** (Go binary footprint <25MB RAM, high tenant density) |
| **Total COGS / Merchant / Month** | **₹188** | **₹16 / month (~$0.19)** |
| **Target SaaS ARPU** | ₹299 / month | **₹299 / month (~$3.60)** |
| **Gross Margin** | ~37% | **~94.6% Gross Margin** |

*Result:* Sustainable profitability even on ₹299/month Tier-2/Tier-3 Indian Kirana pricing, with massive upside from embedded B2B UPI collection & invoice discounting.

---

## Slide 8: Distribution Strategy (Zero-CAC Loops)
1. **CA & Tax Practitioner Network (B2B2B Wedge):**
   - India's **400,000+ Chartered Accountants & GST Practitioners** dread reconciling messy shoebox *parchis* before the 11th of every month (GSTR-1 deadline).
   - VyaparVoice gives CAs a free **1-Click GSTR-1 Clean Export Portal** when they onboard 20+ merchant clients onto voice billing — creating an instant trust-led distribution flywheel.
2. **WhatsApp Viral Invoice & Udhari Loop:**
   - Every GST invoice, Delivery Challan, and UPI Udhari reminder sent by a wholesaler reaches **25–60 downstream kirana retailers** on WhatsApp with a subtle footer: *"Bill generated in 4 seconds via VyaparVoice — Try with your voice"*.
3. **Mandi Trade Associations & Hardware Clusters:**
   - Hyper-local onboarding in Vishwakarma Industrial Area (Jaipur), Chawri Bazar (Delhi), APMC Vashi (Mumbai), and Surat textile markets via regional distributor demos.

---

## Slide 9: Competitive Moat
1. **Hinglish Trade Lexicon:** Native understanding of *bori, carton, peti, dabba, kacha/pakka, baki, challan, parchi, bhaav, last rate* — plus Indian numbering (*lakh, crore, hazaar, pachhis*).
2. **Customer-Specific Rate Memory Graph:** Automatically remembers that Verma ji gets Asian Paints 20L at ₹4,420 while standard rate is ₹4,650.
3. **Cultural Recovery Intelligence:** Protects relationships while accelerating working capital recovery via dynamic cash-discount UPI QR codes.

---

## Slide 10: Roadmap & Vision
- **Now (Hackathon MVP):** Dockerized Go + Next.js app with zero-key startup, 3 core voice workflows, live godown deduction, scannable UPI QR, and bilingual EN/हिं dashboard.
- **Next 90 Days:** Live Wispr Flow + Sarvam Indic ASR streaming, Tally Prime / Busy XML bidirectional sync, and automated WhatsApp Business API daily *udhari* digest.
- **12-Month Vision:** Become the **default voice interface for ₹10+ Lakh Crore of Indian MSME B2B commerce**—turning every shopkeeper's voice into instant GST compliance and faster cashflow.
