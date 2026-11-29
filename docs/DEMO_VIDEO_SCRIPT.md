# VyaparVoice — 3-Minute Hackathon Demo Video Script

**Target Duration:** 3:00 (180 seconds)  
**Theme:** Wispr Flow Hackathon — *Livelihoods & Small Business*  
**Setup:** Screen recording of `http://localhost:3000` (`docker compose up`) alongside split-frame presenter at a trader counter / desk.

---

## [0:00 – 0:30] Hook & The Real Indian MSME Problem
**Visual:** Quick B-roll / split-screen of messy paper *parchis* (handwritten slips), a busy shop counter, and a clunky 20-field GST form. Cut to VyaparVoice dashboard opening cleanly.  
**Presenter (Voiceover):**
> "Every single day, 63 million Indian MSME shopkeepers, mandi traders, and distributors waste **3 hours** punching 20+ form fields into desktop billing software, lose margins to crumpled handwritten *parchis*, and spend **15 awkward hours a week** chasing India's **₹10.7 Lakh Crore** overdue *udhari* problem on WhatsApp.  
> Indian merchants don't work behind quiet desks with keyboards—they run their shops in fast-paced, high-context **Hinglish**, with one hand on the counter and the other on a delivery tempo.  
> Meet **VyaparVoice** — the Voice-First Operating System for Indian MSMEs."

---

## [0:30 – 1:25] Workflow 1: One-Breath GST Invoicing & Delivery Challan
**Visual:** Click the **Voice Command Desk** (`Tap to Speak` / toggle `Simulate Mandi Noise` ON, then run Preset 1). Show the animated voice waveform, filler-word stripping (`"Arre bhaiya... matlab..."`), entity pills lighting up, and the live editable GST Invoice + Delivery Challan rendering instantly.  
**Spoken Hinglish Prompt (on camera):**
> *"Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."*

**Presenter (Voiceover):**
> "Watch what happens from **one single breath** of Hinglish:  
> 1. Our Wispr-inspired voice pipeline strips background mandi noise and fillers, extracts **Ramesh Traders** (`GSTIN 08AABCR...`), resolves **HSN 1512** (Fortune Oil) and **HSN 1006** (Basmati Rice), and computes the intra-state **2.5% CGST + 2.5% SGST** split automatically.  
> 2. Because we mentioned *with delivery challan*, it also prepares **Delivery Challan #DC-2026-0413** with tempo dispatch packages—zero extra clicks.  
> 3. One click on **Save Pakka Bill & Update Godown** writes the invoice to the ledger, deducts 25 cartons and 10 boris from live godown stock, and generates a ready-to-send **WhatsApp GST bill + UPI payment link**."

**Screen Action:** Click **Save Pakka Bill & Update Godown** -> highlight the green confirmation banner and show **Godown Stock** dropping from 142 cartons to 117 cartons. Hover over **Share on WhatsApp** and **Print / PDF**.

---

## [1:25 – 2:10] Workflow 2: Culturally Calibrated Udhari (Payment Recovery) Engine
**Visual:** Click Preset 2 (`Sharma ji ₹35,000 Udhari + QR`). Highlight the 3 cultural tiers on screen alongside the scannable **BHIM / UPI QR Code**.  
**Spoken Hinglish Prompt (on camera):**
> *"Sharma ji ka 35,000 baki hai, unhe polite payment reminder draft karo with UPI QR."*

**Presenter (Voiceover):**
> "In India, harsh automated payment reminders destroy 5-year *vyaparik* relationships. VyaparVoice understands Indian trade etiquette and generates **three culturally calibrated Hinglish tiers**:  
> - **Tier 1 (Polite Pranam):** Warm, zero-friction check-in starting with *Pranam Sharma ji* and an instant UPI link.  
> - **Tier 2 (Cash Discount Incentive):** Watch this—if I pick a **2% same-day cash discount**, VyaparVoice automatically updates both the Hinglish WhatsApp copy *and* the live **scannable UPI QR code** from ₹35,000 down to **₹34,300** (saving Sharma ji ₹700 today).  
> - **Tier 3 (Pre-Dispatch Clearance):** Respectfully holds the next tempo gate-pass until overdue bills clear.  
> Once Sharma ji scans and pays, clicking **Mark Payment Received** drops our pending Udhari Khata balance live."

**Screen Action:** Click Tier 1 -> Tier 2 -> toggle `2%` discount (show QR amount turning into `₹34,300`) -> click **Mark Payment Received** -> show top KPI **Recovered Today** jumping up.

---

## [2:10 – 2:40] Workflow 3: Countertop Quick Stock & Rate Lookup
**Visual:** Toggle the bilingual switcher **`EN | हिं`** briefly to show native Hindi Devanagari support, then click Preset 3 (`Asian Paints 20L Stock & Verma ji Last Rate`).  
**Spoken Hinglish Prompt (on camera):**
> *"Asian Paints 20 litre ka stock aur last rate Verma ji ka?"*

**Presenter (Voiceover):**
> "When a regular contractor calls at the counter, shopkeepers usually flip through three dusty registers. With VyaparVoice, one spoken question returns **Godown Rack C-11** stock (**24 Buckets available**) AND **Verma Hardware's** exact historical rate — **₹4,420/bucket** from November 14, ₹230 below standard rate — with one-click **Bill Verma @ ₹4,420**."

**Screen Action:** Point to the historical rate table (`14 Nov 2026 · #VV-2026-0988 · ₹4,420`) and click **Bill Verma @ ₹4,420** to show instant handoff back to billing.

---

## [2:40 – 3:00] Architecture, Zero-Key Reliability & Closing
**Visual:** Brief architecture overlay / Engine Status badge (`Zero-Key Ready`), terminal showing `docker compose up` -> `http://localhost:3000`.  
**Presenter (Voiceover):**
> "Under the hood, VyaparVoice pairs a **bilingual Next.js + Tailwind UI** with a **high-speed Go Voice Relay**. Our hybrid NLU routes common mandi commands deterministically on-device for **sub-20ms latency and ₹14/merchant/month AI cost**—and works out-of-the-box with **zero API keys** via `docker compose up`.  
> 63 million Indian MSMEs deserve software that speaks *their* language. That's **VyaparVoice**. Thank you!"
