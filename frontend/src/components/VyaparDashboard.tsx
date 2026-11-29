"use client";

import React, { useCallback, useEffect, useState } from "react";
import {
  Activity,
  AlertCircle,
  BookOpen,
  CheckCircle2,
  Clock,
  Cpu,
  FileText,
  IndianRupee,
  Languages,
  MessageCircle,
  Mic,
  Package,
  RefreshCw,
  Search,
  ShieldCheck,
  Sparkles,
  Truck,
  Users,
} from "lucide-react";
import { COPY, formatINR } from "@/lib/i18n";
import {
  ActivityLog,
  DashboardSnapshot,
  DashboardStats,
  Invoice,
  Party,
  Product,
  UdhariReminderPayload,
  UILang,
  VoicePreset,
  VoiceProcessResponse,
} from "@/types/vyapar";
import { GstInvoicePanel } from "./GstInvoicePanel";
import { StockLookupPanel } from "./StockLookupPanel";
import { UdhariRecoveryPanel } from "./UdhariRecoveryPanel";
import { VoiceCommandBar } from "./VoiceCommandBar";

type ActiveTab = "desk" | "udhari" | "godown" | "bills";

export function VyaparDashboard() {
  const [lang, setLang] = useState<UILang>("en");
  const [tab, setTab] = useState<ActiveTab>("desk");
  const [snapshot, setSnapshot] = useState<DashboardSnapshot | null>(null);
  const [transcript, setTranscript] = useState<string>("");
  const [activePresetId, setActivePresetId] = useState<string | null>(
    "preset-gst-bill"
  );
  const [voiceResult, setVoiceResult] = useState<VoiceProcessResponse | null>(
    null
  );
  const [loadingDash, setLoadingDash] = useState<boolean>(true);
  const [processingVoice, setProcessingVoice] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>("");
  const [godownSearch, setGodownSearch] = useState<string>("");
  const [showEngineInfo, setShowEngineInfo] = useState<boolean>(false);

  const t = COPY[lang];

  const runVoiceCommand = useCallback(async (text: string) => {
    if (!text.trim()) return;
    setProcessingVoice(true);
    setErrorMsg("");
    try {
      const res = await fetch("/api/v1/voice/process", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ transcript: text }),
      });
      if (!res.ok) {
        throw new Error(`Voice API returned ${res.status}`);
      }
      const data: VoiceProcessResponse = await res.json();
      setVoiceResult(data);
      setTab("desk");
    } catch (err) {
      setErrorMsg(
        err instanceof Error ? err.message : "Unable to process voice command"
      );
    } finally {
      setProcessingVoice(false);
    }
  }, []);

  const hydrate = useCallback(async () => {
    setLoadingDash(true);
    setErrorMsg("");
    try {
      const res = await fetch("/api/v1/dashboard", { cache: "no-store" });
      if (!res.ok) {
        throw new Error(`Dashboard backend returned ${res.status}`);
      }
      const data: DashboardSnapshot = await res.json();
      setSnapshot(data);
      const firstPreset = data.presets[0];
      if (firstPreset) {
        setTranscript(firstPreset.transcript);
        setActivePresetId(firstPreset.id);
        await runVoiceCommand(firstPreset.transcript);
      }
    } catch (err) {
      setErrorMsg(
        err instanceof Error
          ? err.message
          : "Could not connect to VyaparVoice Go backend"
      );
    } finally {
      setLoadingDash(false);
    }
  }, [runVoiceCommand]);

  useEffect(() => {
    hydrate();
  }, [hydrate]);

  const handleSelectPreset = async (preset: VoicePreset, useNoisy: boolean) => {
    const chosenText = useNoisy ? preset.noisyVariant : preset.transcript;
    setActivePresetId(preset.id);
    setTranscript(chosenText);
    await runVoiceCommand(chosenText);
  };

  const handleInvoiceSaved = (
    savedInvoice: Invoice,
    updatedInventory: Product[],
    updatedStats: unknown
  ) => {
    setSnapshot((prev) => {
      if (!prev) return prev;
      const nextStats = (updatedStats as DashboardStats) || prev.stats;
      const nextParties = prev.parties.map((p) =>
        p.id === savedInvoice.partyId
          ? {
              ...p,
              outstanding: p.outstanding + savedInvoice.grandTotal,
              lastBillNo: savedInvoice.invoiceNo,
              lastBillDate: savedInvoice.invoiceDate,
            }
          : p
      );
      const newActivity: ActivityLog = {
        id: `act-${Date.now()}`,
        timestamp: "Just now",
        intent: "GST_INVOICE",
        title: `Saved Pakka Bill #${savedInvoice.invoiceNo}`,
        detail: `${savedInvoice.partyName} · ${savedInvoice.items.length} items${
          savedInvoice.withChallan && savedInvoice.challan
            ? ` (Challan ${savedInvoice.challan.challanNo})`
            : ""
        }`,
        amountLabel: `₹${formatINR(savedInvoice.grandTotal)}`,
      };
      return {
        ...prev,
        inventory: updatedInventory || prev.inventory,
        invoices: [savedInvoice, ...prev.invoices],
        parties: nextParties,
        stats: nextStats,
        activities: [newActivity, ...prev.activities].slice(0, 15),
      };
    });
  };

  const handleUdhariUpdated = (
    nextUdhari: UdhariReminderPayload,
    activities?: unknown
  ) => {
    setVoiceResult((prev) =>
      prev ? { ...prev, udhari: nextUdhari } : prev
    );
    if (Array.isArray(activities)) {
      setSnapshot((prev) =>
        prev ? { ...prev, activities: activities as ActivityLog[] } : prev
      );
    }
  };

  const handleUdhariSettled = (payload: {
    party: unknown;
    parties: unknown;
    stats: unknown;
    activities: unknown;
  }) => {
    setSnapshot((prev) =>
      prev
        ? {
            ...prev,
            parties: (payload.parties as Party[]) || prev.parties,
            stats: (payload.stats as DashboardStats) || prev.stats,
            activities:
              (payload.activities as ActivityLog[]) || prev.activities,
          }
        : prev
    );
    const updatedParty = payload.party as Party | undefined;
    if (updatedParty) {
      setVoiceResult((prev) =>
        prev?.udhari
          ? {
              ...prev,
              udhari: {
                ...prev.udhari,
                ledgerBalance: updatedParty.outstanding,
              },
            }
          : prev
      );
    }
  };

  const handleResetDemo = async () => {
    setLoadingDash(true);
    try {
      const res = await fetch("/api/v1/demo/reset", { method: "POST" });
      if (res.ok) {
        const data: DashboardSnapshot = await res.json();
        setSnapshot(data);
        const firstPreset = data.presets[0];
        if (firstPreset) {
          setActivePresetId(firstPreset.id);
          setTranscript(firstPreset.transcript);
          await runVoiceCommand(firstPreset.transcript);
        }
      }
    } finally {
      setLoadingDash(false);
    }
  };

  if (loadingDash && !snapshot) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center bg-[#FAF8F5] p-6 text-center">
        <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[#EA580C] text-white shadow-md">
          <Mic className="h-7 w-7 animate-pulse" />
        </div>
        <h1 className="mt-4 text-xl font-bold text-[#162A45]">
          Starting VyaparVoice OS...
        </h1>
        <p className="mt-1 text-sm text-slate-500">
          Warming up Hinglish NLU Engine & Godown Ledger (Zero-Secret-Key Mode)
        </p>
      </div>
    );
  }

  const merchant = snapshot?.merchant;
  const stats = snapshot?.stats;

  const filteredInventory = (snapshot?.inventory || []).filter((item) => {
    if (!godownSearch.trim()) return true;
    const q = godownSearch.toLowerCase();
    return (
      item.name.toLowerCase().includes(q) ||
      item.sku.toLowerCase().includes(q) ||
      item.hsnCode.includes(q) ||
      item.category.toLowerCase().includes(q)
    );
  });

  return (
    <div className="min-h-screen bg-[#FAF8F5] pb-14">
      {/* Top Navbar */}
      <header className="no-print sticky top-0 z-30 border-b border-[#E5E0D8] bg-white/95 backdrop-blur">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-gradient-to-br from-[#162A45] to-[#24446E] text-white shadow-sm">
              <Mic className="h-5 w-5 text-[#F97316]" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-lg font-extrabold tracking-tight text-[#162A45] sm:text-xl">
                  VyaparVoice{" "}
                  <span className="font-semibold text-[#EA580C]">
                    व्यापारवॉइस
                  </span>
                </h1>
                <span className="hidden rounded-full bg-orange-50 px-2.5 py-0.5 text-[11px] font-bold text-[#EA580C] sm:inline-block">
                  Wispr Flow Hackathon
                </span>
              </div>
              <p className="text-xs text-slate-500">{t.tagline}</p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {merchant && (
              <div className="hidden rounded-xl border border-[#E5E0D8] bg-[#FAF8F5] px-3 py-1.5 text-xs md:block">
                <p className="font-bold text-[#162A45]">
                  {lang === "hi" ? merchant.hindiName : merchant.name}
                </p>
                <p className="font-mono text-[11px] text-slate-500">
                  GSTIN: {merchant.gstin} · {merchant.city}
                </p>
              </div>
            )}

            <button
              type="button"
              onClick={() => setShowEngineInfo((v) => !v)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs font-bold text-emerald-800 hover:bg-emerald-100"
            >
              <ShieldCheck className="h-4 w-4" />
              <span>
                {snapshot?.zeroKeyMode ? "Zero-Key Ready" : "Hybrid Relay"}
              </span>
            </button>

            <button
              type="button"
              onClick={() => setLang((prev) => (prev === "en" ? "hi" : "en"))}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-white px-3 py-2 text-xs font-bold text-[#162A45] hover:bg-[#FAF8F5]"
            >
              <Languages className="h-4 w-4 text-[#EA580C]" />
              <span>{lang === "en" ? "EN | हिं" : "हिं | EN"}</span>
            </button>

            <button
              type="button"
              onClick={handleResetDemo}
              title={t.actions.resetDemo}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-white px-3 py-2 text-xs font-semibold text-slate-600 hover:bg-[#FAF8F5]"
            >
              <RefreshCw className="h-3.5 w-3.5" />
              <span className="hidden sm:inline">{t.actions.resetDemo}</span>
            </button>
          </div>
        </div>

        {/* Engine Readiness Popover Strip */}
        {showEngineInfo && snapshot && (
          <div className="border-t border-[#E5E0D8] bg-[#FAF8F5] px-4 py-3 sm:px-6">
            <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 text-xs">
              <div className="flex flex-wrap items-center gap-3">
                <span className="inline-flex items-center gap-1.5 font-bold text-[#162A45]">
                  <Cpu className="h-4 w-4 text-emerald-600" />
                  Active Mode: {snapshot.engineMode}
                </span>
                <span className="text-slate-600">
                  Zero-Secret-Key Startup:{" "}
                  <strong className="text-emerald-700">Enabled</strong> (runs
                  full Hinglish NLU locally with no external API keys required).
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {Object.entries(snapshot.cloudConfigured || {}).map(
                  ([k, ready]) => (
                    <span
                      key={k}
                      className={`rounded-lg px-2 py-0.5 font-mono text-[11px] ${
                        ready
                          ? "bg-emerald-100 text-emerald-800"
                          : "bg-slate-200 text-slate-600"
                      }`}
                    >
                      {k}: {ready ? "connected" : "mock-fallback"}
                    </span>
                  )
                )}
              </div>
            </div>
          </div>
        )}

        {/* Navigation Tabs */}
        <div className="mx-auto flex max-w-7xl gap-1 overflow-x-auto px-4 pt-1 sm:px-6">
          {(
            [
              { id: "desk", label: t.tabs.desk, icon: Mic },
              { id: "udhari", label: t.tabs.udhari, icon: Users },
              { id: "godown", label: t.tabs.godown, icon: Package },
              { id: "bills", label: t.tabs.bills, icon: FileText },
            ] as const
          ).map((item) => {
            const Icon = item.icon;
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => setTab(item.id)}
                className={`inline-flex shrink-0 items-center gap-2 border-b-2 px-4 py-2.5 text-xs font-bold transition sm:text-sm ${
                  active
                    ? "border-[#EA580C] text-[#EA580C]"
                    : "border-transparent text-slate-600 hover:text-[#162A45]"
                }`}
              >
                <Icon className="h-4 w-4" />
                {item.label}
              </button>
            );
          })}
        </div>
      </header>

      <main className="mx-auto max-w-7xl space-y-6 px-4 pt-6 sm:px-6">
        {errorMsg && (
          <div className="no-print flex items-center gap-2 rounded-2xl border border-red-200 bg-red-50 px-4 py-3 text-sm font-medium text-red-800">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        )}

        {/* KPI Impact Strip */}
        {stats && (
          <section className="no-print grid grid-cols-2 gap-3 lg:grid-cols-5">
            <div className="rounded-2xl border border-[#E5E0D8] bg-white p-3.5 shadow-sm">
              <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500">
                {t.kpis.overdue}
              </p>
              <p className="mt-1 font-mono text-xl font-extrabold text-[#EA580C]">
                ₹{formatINR(stats.totalOverdueUdhari)}
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                Micro-view of ₹10.7L Cr MSME trap
              </p>
            </div>
            <div className="rounded-2xl border border-[#E5E0D8] bg-white p-3.5 shadow-sm">
              <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500">
                {t.kpis.recovered}
              </p>
              <p className="mt-1 font-mono text-xl font-extrabold text-emerald-600">
                ₹{formatINR(stats.recoveredToday)}
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                Via UPI QR & polite nudges
              </p>
            </div>
            <div className="rounded-2xl border border-[#E5E0D8] bg-white p-3.5 shadow-sm">
              <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500">
                {t.kpis.bills}
              </p>
              <p className="mt-1 font-mono text-xl font-extrabold text-[#162A45]">
                {stats.invoicesGenerated}{" "}
                <span className="text-xs font-semibold text-purple-700">
                  ({stats.challansIssued} DC)
                </span>
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                GSTR-1 & HSN compliant
              </p>
            </div>
            <div className="rounded-2xl border border-[#E5E0D8] bg-white p-3.5 shadow-sm">
              <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500">
                {t.kpis.timeSaved}
              </p>
              <p className="mt-1 font-mono text-xl font-extrabold text-[#162A45]">
                {stats.minutesSavedToday} mins
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                {stats.manualFieldsBypassed}+ form fields skipped
              </p>
            </div>
            <div className="col-span-2 rounded-2xl border border-[#E5E0D8] bg-white p-3.5 shadow-sm lg:col-span-1">
              <p className="text-[11px] font-bold uppercase tracking-wider text-slate-500">
                {t.kpis.parchis}
              </p>
              <p className="mt-1 font-mono text-xl font-extrabold text-[#162A45]">
                {stats.parchisDigitized}{" "}
                <span className="text-xs font-semibold text-amber-600">
                  · {stats.lowStockCount} low stock
                </span>
              </p>
              <p className="mt-0.5 text-[11px] text-slate-500">
                Zero handwritten leaks
              </p>
            </div>
          </section>
        )}

        {/* TAB 1: VOICE COMMAND DESK */}
        {tab === "desk" && snapshot && (
          <div className="space-y-6">
            <VoiceCommandBar
              lang={lang}
              transcript={transcript}
              onTranscriptChange={setTranscript}
              presets={snapshot.presets}
              activePresetId={activePresetId}
              onSelectPreset={handleSelectPreset}
              onExecute={(override) => runVoiceCommand(override ?? transcript)}
              loading={processingVoice}
              telemetry={voiceResult?.telemetry}
              zeroKeyMode={snapshot.zeroKeyMode}
            />

            {/* Workflow Output Stage */}
            {voiceResult && (
              <section className="space-y-4">
                <div className="no-print flex flex-col gap-2 rounded-2xl border border-[#E5E0D8] bg-[#162A45] px-5 py-4 text-white sm:flex-row sm:items-center sm:justify-between">
                  <div>
                    <div className="flex items-center gap-2 text-xs font-bold uppercase tracking-wider text-orange-300">
                      <Sparkles className="h-3.5 w-3.5" />
                      {voiceResult.intent === "GST_INVOICE"
                        ? t.workflows.invoiceTitle
                        : voiceResult.intent === "UDHARI_REMINDER"
                        ? t.workflows.udhariTitle
                        : t.workflows.stockTitle}
                    </div>
                    <p className="mt-1 text-sm font-semibold sm:text-base">
                      {lang === "hi"
                        ? voiceResult.hindiSummary
                        : voiceResult.summary}
                    </p>
                  </div>
                  <div className="flex shrink-0 flex-wrap gap-1.5">
                    {snapshot.presets.slice(0, 3).map((p, idx) => (
                      <button
                        key={p.id}
                        type="button"
                        onClick={() => handleSelectPreset(p, false)}
                        className={`rounded-xl px-3 py-1.5 text-xs font-bold transition ${
                          activePresetId === p.id
                            ? "bg-[#EA580C] text-white"
                            : "bg-white/10 text-slate-200 hover:bg-white/20"
                        }`}
                      >
                        Workflow {idx + 1}
                      </button>
                    ))}
                  </div>
                </div>

                {voiceResult.intent === "GST_INVOICE" &&
                  voiceResult.invoice && (
                    <GstInvoicePanel
                      lang={lang}
                      invoice={voiceResult.invoice}
                      merchant={snapshot.merchant}
                      inventory={snapshot.inventory}
                      onSaved={handleInvoiceSaved}
                    />
                  )}

                {voiceResult.intent === "UDHARI_REMINDER" &&
                  voiceResult.udhari && (
                    <UdhariRecoveryPanel
                      lang={lang}
                      udhari={voiceResult.udhari}
                      onUpdated={handleUdhariUpdated}
                      onSettled={handleUdhariSettled}
                    />
                  )}

                {voiceResult.intent === "STOCK_RATE_LOOKUP" &&
                  voiceResult.stockLookup && (
                    <StockLookupPanel
                      lang={lang}
                      lookup={voiceResult.stockLookup}
                      onQuickBillParty={(cmd) => {
                        setActivePresetId(null);
                        setTranscript(cmd);
                        runVoiceCommand(cmd);
                      }}
                    />
                  )}
              </section>
            )}

            {/* Live Vyapar Activity Feed */}
            <section className="no-print rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm">
              <div className="flex items-center justify-between border-b border-[#F3EFE8] pb-3">
                <div className="flex items-center gap-2">
                  <Activity className="h-4 w-4 text-[#EA580C]" />
                  <h3 className="text-sm font-bold uppercase tracking-wider text-[#162A45]">
                    {lang === "hi"
                      ? "आज की वॉइस गतिविधि"
                      : "Today's Counter Voice Log"}
                  </h3>
                </div>
                <span className="text-xs text-slate-500">
                  Real-time audit trail
                </span>
              </div>
              <div className="mt-3 divide-y divide-[#F3EFE8]">
                {snapshot.activities.slice(0, 6).map((act) => (
                  <div
                    key={act.id}
                    className="flex flex-wrap items-center justify-between gap-2 py-2.5 text-xs"
                  >
                    <div className="flex items-center gap-3">
                      <span className="rounded-lg bg-[#FAF8F5] px-2 py-1 font-mono text-[11px] font-semibold text-slate-500 border border-[#E5E0D8]">
                        {act.timestamp}
                      </span>
                      <div>
                        <p className="font-bold text-[#162A45]">{act.title}</p>
                        <p className="text-slate-500">{act.detail}</p>
                      </div>
                    </div>
                    <span className="font-mono text-sm font-bold text-[#162A45]">
                      {act.amountLabel}
                    </span>
                  </div>
                ))}
              </div>
            </section>
          </div>
        )}

        {/* TAB 2: UDHARI KHATA */}
        {tab === "udhari" && snapshot && (
          <section className="space-y-4">
            <div className="rounded-3xl border border-amber-200 bg-amber-50/70 p-5">
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div>
                  <h2 className="text-lg font-bold text-[#162A45]">
                    {lang === "hi"
                      ? "पार्टी-वार उधारी खाता व वसूली कंसोल"
                      : "Party-Wise Udhari Khata & Recovery Queue"}
                  </h2>
                  <p className="text-xs text-slate-600">
                    Indian MSMEs lose 15 hrs/week chasing ₹10.7 Lakh Crore in
                    delayed payments. Launch culturally calibrated Hinglish
                    follow-ups in 1 click.
                  </p>
                </div>
                <div className="rounded-2xl bg-white px-4 py-2 text-right border border-amber-200">
                  <p className="text-[11px] font-bold uppercase text-slate-500">
                    Total Pending Khata
                  </p>
                  <p className="font-mono text-xl font-extrabold text-[#EA580C]">
                    ₹{formatINR(snapshot.stats.totalOverdueUdhari)}
                  </p>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              {snapshot.parties.map((party) => {
                const utilPct = Math.min(
                  100,
                  Math.round(
                    (party.outstanding / Math.max(party.creditLimit, 1)) * 100
                  )
                );
                return (
                  <div
                    key={party.id}
                    className="rounded-2xl border border-[#E5E0D8] bg-white p-5 shadow-sm"
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <p className="text-base font-bold text-[#162A45]">
                          {party.name}
                        </p>
                        <p className="text-xs text-slate-500">
                          {party.city} ({party.state}) · GSTIN: {party.gstin}
                        </p>
                        <p className="mt-0.5 text-[11px] text-slate-500">
                          {party.relationship} · Last Bill #{party.lastBillNo} (
                          {party.lastBillDate})
                        </p>
                      </div>
                      <span
                        className={`rounded-full px-2.5 py-1 text-xs font-bold ${
                          party.outstanding <= 0
                            ? "bg-emerald-100 text-emerald-800"
                            : party.overdueDays > 20
                            ? "bg-red-100 text-red-800"
                            : "bg-amber-100 text-amber-800"
                        }`}
                      >
                        {party.outstanding <= 0
                          ? "Cleared"
                          : `${party.overdueDays}d overdue`}
                      </span>
                    </div>

                    <div className="mt-4 flex items-baseline justify-between">
                      <div>
                        <p className="text-[11px] font-semibold uppercase text-slate-500">
                          Outstanding Balance
                        </p>
                        <p className="font-mono text-2xl font-extrabold text-[#162A45]">
                          ₹{formatINR(party.outstanding)}
                        </p>
                      </div>
                      <div className="text-right text-xs text-slate-500">
                        Credit Limit:{" "}
                        <span className="font-mono font-semibold">
                          ₹{formatINR(party.creditLimit)}
                        </span>
                      </div>
                    </div>

                    <div className="mt-2 h-2 w-full overflow-hidden rounded-full bg-slate-100">
                      <div
                        className={`h-full rounded-full ${
                          utilPct > 75 ? "bg-red-500" : "bg-[#EA580C]"
                        }`}
                        style={{ width: `${utilPct}%` }}
                      />
                    </div>

                    <div className="mt-4 flex flex-wrap gap-2">
                      <button
                        type="button"
                        onClick={() => {
                          const cmd = `${party.name} ka ${Math.round(
                            party.outstanding || 15000
                          )} baki hai, polite payment reminder draft karo with UPI QR.`;
                          setActivePresetId(null);
                          setTranscript(cmd);
                          runVoiceCommand(cmd);
                        }}
                        className="inline-flex flex-1 items-center justify-center gap-1.5 rounded-xl bg-[#162A45] px-3 py-2 text-xs font-bold text-white hover:bg-[#1E3A5F]"
                      >
                        <MessageCircle className="h-3.5 w-3.5 text-emerald-400" />
                        Draft Cultural Reminder + QR
                      </button>

                      {party.outstanding > 0 && (
                        <button
                          type="button"
                          onClick={async () => {
                            const res = await fetch("/api/v1/udhari/settle", {
                              method: "POST",
                              headers: { "Content-Type": "application/json" },
                              body: JSON.stringify({
                                partyId: party.id,
                                amount: party.outstanding,
                                mode: "UPI",
                                refNote: "Khata cleared",
                              }),
                            });
                            if (res.ok) {
                              const data = await res.json();
                              handleUdhariSettled(data);
                            }
                          }}
                          className="inline-flex items-center gap-1 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs font-bold text-emerald-800 hover:bg-emerald-100"
                        >
                          <CheckCircle2 className="h-3.5 w-3.5" />
                          Settle
                        </button>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          </section>
        )}

        {/* TAB 3: GODOWN & RATE BOOK */}
        {tab === "godown" && snapshot && (
          <section className="space-y-5">
            <div className="rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div>
                  <h2 className="text-lg font-bold text-[#162A45]">
                    {lang === "hi"
                      ? "लाइव गोदाम स्टॉक व HSN मास्टर"
                      : "Live Godown Inventory & HSN Rate Master"}
                  </h2>
                  <p className="text-xs text-slate-500">
                    Stock automatically deducts whenever you save a voice GST
                    invoice. Click any item to run a countertop voice query.
                  </p>
                </div>
                <div className="relative w-full sm:w-72">
                  <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
                  <input
                    type="text"
                    value={godownSearch}
                    onChange={(e) => setGodownSearch(e.target.value)}
                    placeholder="Search SKU, item, HSN..."
                    className="w-full rounded-xl border border-[#D9D2C7] bg-[#FAF8F5] py-2 pl-9 pr-3 text-xs font-medium focus:border-[#EA580C] focus:bg-white focus:outline-none"
                  />
                </div>
              </div>

              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[760px] text-left text-xs">
                  <thead>
                    <tr className="border-b border-[#E5E0D8] bg-[#FAF8F5] text-[11px] font-bold uppercase text-slate-600">
                      <th className="px-3 py-2.5">SKU & Item</th>
                      <th className="px-2 py-2.5">HSN / GST</th>
                      <th className="px-2 py-2.5">Godown Bay</th>
                      <th className="px-2 py-2.5 text-right">Stock</th>
                      <th className="px-2 py-2.5 text-right">Std Rate</th>
                      <th className="px-2 py-2.5 text-right">MRP</th>
                      <th className="px-3 py-2.5 text-right">Action</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#F3EFE8]">
                    {filteredInventory.map((item) => {
                      const isLow = item.stockQty <= item.reorderLevel;
                      return (
                        <tr key={item.id} className="hover:bg-[#FAF8F5]/70">
                          <td className="px-3 py-3">
                            <p className="font-bold text-[#162A45]">
                              {item.name}
                            </p>
                            <p className="text-[11px] text-slate-500">
                              {item.sku} · {item.hindiName}
                            </p>
                          </td>
                          <td className="px-2 py-3 font-mono">
                            <span className="font-semibold text-[#162A45]">
                              {item.hsnCode}
                            </span>{" "}
                            <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px]">
                              {item.gstSlab}%
                            </span>
                          </td>
                          <td className="px-2 py-3 text-slate-700">
                            {item.godownRack}
                          </td>
                          <td className="px-2 py-3 text-right">
                            <span
                              className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 font-mono font-bold ${
                                isLow
                                  ? "bg-amber-100 text-amber-800"
                                  : "bg-emerald-50 text-emerald-700"
                              }`}
                            >
                              {item.stockQty} {item.unitShort}
                            </span>
                          </td>
                          <td className="px-2 py-3 text-right font-mono font-bold text-[#162A45]">
                            ₹{formatINR(item.standardRate)}
                          </td>
                          <td className="px-2 py-3 text-right font-mono text-slate-500">
                            ₹{formatINR(item.mrp)}
                          </td>
                          <td className="px-3 py-3 text-right">
                            <button
                              type="button"
                              onClick={() => {
                                const cmd = `${item.aliases[0] || item.name} ka stock aur rate batao`;
                                setActivePresetId(null);
                                setTranscript(cmd);
                                runVoiceCommand(cmd);
                              }}
                              className="rounded-lg border border-[#E5E0D8] bg-[#FAF8F5] px-2.5 py-1 text-[11px] font-bold text-[#162A45] hover:border-[#EA580C] hover:text-[#EA580C]"
                            >
                              Voice Lookup
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Party Rate Memory Ledger */}
            <div className="rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm">
              <div className="flex items-center gap-2 border-b border-[#F3EFE8] pb-3">
                <BookOpen className="h-4 w-4 text-[#EA580C]" />
                <h3 className="text-sm font-bold uppercase tracking-wider text-[#162A45]">
                  Historical Party-Specific Rate Memory
                </h3>
              </div>
              <div className="mt-3 overflow-x-auto">
                <table className="w-full min-w-[640px] text-left text-xs">
                  <thead>
                    <tr className="border-b border-[#E5E0D8] text-slate-500">
                      <th className="py-2 font-semibold">Date</th>
                      <th className="py-2 font-semibold">Party</th>
                      <th className="py-2 font-semibold">Invoice</th>
                      <th className="py-2 font-semibold text-right">Qty</th>
                      <th className="py-2 font-semibold text-right">
                        Billed Rate
                      </th>
                      <th className="py-2 pl-4 font-semibold">Context Note</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#F3EFE8]">
                    {snapshot.rateHistory.map((rh) => (
                      <tr key={rh.id}>
                        <td className="py-2.5 text-slate-600">{rh.date}</td>
                        <td className="py-2.5 font-bold text-[#162A45]">
                          {rh.partyName}
                        </td>
                        <td className="py-2.5 font-mono text-slate-600">
                          {rh.invoiceNo}
                        </td>
                        <td className="py-2.5 text-right font-mono">
                          {rh.quantity} {rh.unit}
                        </td>
                        <td className="py-2.5 text-right font-mono font-bold text-[#EA580C]">
                          ₹{formatINR(rh.rate)}
                        </td>
                        <td className="py-2.5 pl-4 text-slate-500">
                          {rh.note}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </section>
        )}

        {/* TAB 4: PAKKA BILLS & CHALLANS */}
        {tab === "bills" && snapshot && (
          <section className="space-y-4">
            <div className="rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm">
              <div className="flex items-center justify-between border-b border-[#F3EFE8] pb-3">
                <div>
                  <h2 className="text-lg font-bold text-[#162A45]">
                    {lang === "hi"
                      ? "पक्के GST बिल व डिलीवरी चालान रजिस्टर"
                      : "Pakka GST Invoices & Delivery Challans"}
                  </h2>
                  <p className="text-xs text-slate-500">
                    Every voice bill generates GSTR-1 ready HSN slabs and
                    optional tempo dispatch challans.
                  </p>
                </div>
                <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-3 py-1 text-xs font-bold text-emerald-700">
                  <IndianRupee className="h-3.5 w-3.5" />
                  {snapshot.invoices.length} Bills
                </span>
              </div>

              <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
                {snapshot.invoices.map((inv) => (
                  <div
                    key={inv.id}
                    className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-4"
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="font-mono text-sm font-extrabold text-[#162A45]">
                            #{inv.invoiceNo}
                          </span>
                          <span
                            className={`rounded-full px-2 py-0.5 text-[10px] font-bold ${
                              inv.status === "OVERDUE"
                                ? "bg-amber-100 text-amber-800"
                                : "bg-emerald-100 text-emerald-800"
                            }`}
                          >
                            {inv.status}
                          </span>
                          {inv.withChallan && inv.challan && (
                            <span className="inline-flex items-center gap-1 rounded-full bg-purple-100 px-2 py-0.5 text-[10px] font-bold text-purple-800">
                              <Truck className="h-3 w-3" />
                              {inv.challan.challanNo}
                            </span>
                          )}
                        </div>
                        <p className="mt-1 text-sm font-bold text-[#162A45]">
                          {inv.partyName}
                        </p>
                        <p className="text-xs text-slate-500">
                          {inv.invoiceDate} · {inv.supplyType} · Tax ₹
                          {formatINR(inv.totalTax)}
                        </p>
                      </div>

                      <p className="font-mono text-lg font-extrabold text-[#162A45]">
                        ₹{formatINR(inv.grandTotal)}
                      </p>
                    </div>

                    {inv.voiceSourceSummary && (
                      <p className="mt-2 rounded-xl bg-white px-3 py-1.5 text-[11px] text-slate-600 border border-[#E5E0D8]">
                        <Clock className="mr-1 inline h-3 w-3 text-[#EA580C]" />
                        {inv.voiceSourceSummary}
                      </p>
                    )}

                    <div className="mt-3 flex flex-wrap gap-2">
                      <button
                        type="button"
                        onClick={() => {
                          setVoiceResult({
                            intent: "GST_INVOICE",
                            summary: `Loaded Bill #${inv.invoiceNo} for ${inv.partyName}`,
                            hindiSummary: `${inv.partyName} का बिल #${inv.invoiceNo} लोड किया गया`,
                            telemetry: voiceResult?.telemetry || {
                              engineMode: snapshot.engineMode,
                              rawTranscript: inv.voiceSourceSummary,
                              cleanedTranscript: inv.voiceSourceSummary,
                              noiseSuppressed: false,
                              fillersRemoved: [],
                              latencyMs: 5,
                              confidence: 1,
                              detectedLanguage: "Saved Pakka Bill",
                              extractedEntities: [],
                              manualFieldsSaved: 20,
                              estimatedTimeSaved: "4m saved",
                            },
                            invoice: inv,
                            suggestedNext: [],
                          });
                          setTab("desk");
                        }}
                        className="rounded-xl bg-[#162A45] px-3 py-1.5 text-xs font-bold text-white hover:bg-[#1E3A5F]"
                      >
                        View / Print Invoice
                      </button>

                      {inv.whatsappShareLink && (
                        <a
                          href={inv.whatsappShareLink}
                          target="_blank"
                          rel="noreferrer"
                          className="inline-flex items-center gap-1 rounded-xl bg-emerald-600 px-3 py-1.5 text-xs font-bold text-white hover:bg-emerald-700"
                        >
                          <MessageCircle className="h-3.5 w-3.5" />
                          WhatsApp
                        </a>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </section>
        )}
      </main>
    </div>
  );
}
