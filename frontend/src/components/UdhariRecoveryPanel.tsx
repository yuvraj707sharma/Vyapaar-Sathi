"use client";

import React, { useEffect, useState } from "react";
import {
  BadgePercent,
  Check,
  CheckCircle2,
  Clock,
  Copy,
  HandCoins,
  MessageCircle,
  Send,
  Sparkles,
} from "lucide-react";
import { COPY, formatINR } from "@/lib/i18n";
import { UdhariReminderPayload, UILang } from "@/types/vyapar";
import { UpiQrCard } from "./UpiQrCard";

interface UdhariRecoveryPanelProps {
  lang: UILang;
  udhari: UdhariReminderPayload;
  onUpdated: (
    nextUdhari: UdhariReminderPayload,
    activities?: unknown
  ) => void;
  onSettled: (payload: {
    party: unknown;
    parties: unknown;
    stats: unknown;
    activities: unknown;
  }) => void;
}

export function UdhariRecoveryPanel({
  lang,
  udhari,
  onUpdated,
  onSettled,
}: UdhariRecoveryPanelProps) {
  const t = COPY[lang];
  const [selectedTier, setSelectedTier] = useState<number>(
    udhari.recommendedTier || 1
  );
  const [discountPct, setDiscountPct] = useState<number>(2);
  const [editableMsg, setEditableMsg] = useState<string>("");
  const [copied, setCopied] = useState(false);
  const [settledDone, setSettledDone] = useState(false);
  const [busy, setBusy] = useState(false);

  const activeTierObj =
    udhari.tiers.find((tier) => tier.tier === selectedTier) || udhari.tiers[0];

  useEffect(() => {
    setSelectedTier(udhari.recommendedTier || 1);
    setSettledDone(udhari.ledgerBalance <= 0);
  }, [udhari.partyId, udhari.originalAmount, udhari.recommendedTier, udhari.ledgerBalance]);

  useEffect(() => {
    if (activeTierObj) {
      setEditableMsg(activeTierObj.message);
    }
  }, [activeTierObj]);

  const refreshDiscount = async (pct: number) => {
    setDiscountPct(pct);
    setBusy(true);
    try {
      const res = await fetch("/api/v1/udhari/reminder", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          partyId: udhari.partyId,
          amount: udhari.originalAmount,
          discountPct: pct,
          tier: selectedTier,
          markSent: false,
        }),
      });
      if (res.ok) {
        const data = await res.json();
        onUpdated(data.udhari, data.activities);
      }
    } finally {
      setBusy(false);
    }
  };

  const logReminderSent = async () => {
    try {
      const res = await fetch("/api/v1/udhari/reminder", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          partyId: udhari.partyId,
          amount: udhari.originalAmount,
          discountPct,
          tier: selectedTier,
          markSent: true,
        }),
      });
      if (res.ok) {
        const data = await res.json();
        onUpdated(data.udhari, data.activities);
      }
    } catch {
      // ignore logging error
    }
  };

  const handleMarkPaid = async () => {
    setBusy(true);
    try {
      const res = await fetch("/api/v1/udhari/settle", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          partyId: udhari.partyId,
          amount: activeTierObj.payableAmount,
          mode: "UPI",
          refNote: `Bill #${udhari.referenceBillNo} (${activeTierObj.title})`,
        }),
      });
      if (res.ok) {
        const data = await res.json();
        setSettledDone(true);
        onSettled(data);
      }
    } finally {
      setBusy(false);
    }
  };

  const handleCopyMessage = async () => {
    try {
      await navigator.clipboard.writeText(editableMsg);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // ignore
    }
  };

  const customWhatsAppUrl = `https://wa.me/${udhari.partyPhone.replace(
    /\D/g,
    ""
  )}?text=${encodeURIComponent(editableMsg)}`;

  return (
    <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
      {/* Left: 3-Tier Cultural Tone Engine + WhatsApp Draft */}
      <div className="space-y-4 rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm lg:col-span-8">
        <div className="flex flex-col gap-3 border-b border-[#F3EFE8] pb-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <span className="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-1 text-xs font-bold text-amber-800">
                <Clock className="h-3.5 w-3.5" />
                {udhari.overdueDays} Days Overdue
              </span>
              <span className="rounded-full bg-slate-100 px-2.5 py-1 font-mono text-xs font-semibold text-slate-700">
                Ref #{udhari.referenceBillNo} · {udhari.lastBillDate}
              </span>
            </div>
            <h3 className="mt-2 text-xl font-bold text-[#162A45]">
              {udhari.partyName}
            </h3>
            <p className="text-xs text-slate-500">
              {udhari.city} · {udhari.relationship} · WhatsApp +{udhari.partyPhone}
            </p>
          </div>

          <div className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] px-4 py-3 text-left sm:text-right">
            <p className="text-[11px] font-bold uppercase text-slate-500">
              {settledDone ? "Settled Status" : "Baki / Overdue Amount"}
            </p>
            <p
              className={`font-mono text-2xl font-extrabold ${
                settledDone ? "text-emerald-600" : "text-[#EA580C]"
              }`}
            >
              {settledDone ? "₹0 (Cleared)" : `₹${formatINR(udhari.originalAmount)}`}
            </p>
          </div>
        </div>

        {/* 3 Cultural Tiers Selector */}
        <div>
          <p className="mb-2 flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-slate-500">
            <Sparkles className="h-3.5 w-3.5 text-[#EA580C]" />
            Select Culturally Calibrated Tone (Relationship-Safe Vasooli)
          </p>
          <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
            {udhari.tiers.map((tier) => {
              const isSelected = tier.tier === selectedTier;
              const isRec = tier.tier === udhari.recommendedTier;
              return (
                <button
                  key={tier.tier}
                  type="button"
                  onClick={() => setSelectedTier(tier.tier)}
                  className={`relative rounded-2xl border p-3.5 text-left transition ${
                    isSelected
                      ? "border-[#162A45] bg-[#162A45] text-white shadow-sm"
                      : "border-[#E5E0D8] bg-[#FAF8F5] text-[#162A45] hover:bg-white"
                  }`}
                >
                  {isRec && (
                    <span
                      className={`mb-1 inline-block rounded-full px-2 py-0.5 text-[10px] font-bold uppercase ${
                        isSelected
                          ? "bg-[#EA580C] text-white"
                          : "bg-orange-100 text-[#EA580C]"
                      }`}
                    >
                      Recommended
                    </span>
                  )}
                  <p className="text-sm font-bold">
                    {lang === "hi" ? tier.hindiTitle : tier.title}
                  </p>
                  <p
                    className={`mt-1 text-xs ${
                      isSelected ? "text-slate-200" : "text-slate-500"
                    }`}
                  >
                    {tier.toneBadge}
                  </p>
                  <p className="mt-2 font-mono text-sm font-bold">
                    Payable: ₹{formatINR(tier.payableAmount)}
                  </p>
                </button>
              );
            })}
          </div>
        </div>

        {/* Tier 2 Cash Discount Control */}
        {selectedTier === 2 && (
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-emerald-50/70 p-3.5">
            <div className="flex items-center gap-2">
              <BadgePercent className="h-5 w-5 text-emerald-700" />
              <div>
                <p className="text-xs font-bold text-emerald-900">
                  Same-Day Cash Discount Incentive
                </p>
                <p className="text-xs text-emerald-700">
                  Instant ₹{formatINR(activeTierObj.discountAmount)} discount
                  updates both message copy & UPI QR automatically!
                </p>
              </div>
            </div>
            <div className="flex items-center gap-1.5">
              {[1, 1.5, 2, 3].map((pct) => (
                <button
                  key={pct}
                  type="button"
                  disabled={busy}
                  onClick={() => refreshDiscount(pct)}
                  className={`rounded-xl px-3 py-1.5 font-mono text-xs font-bold transition ${
                    discountPct === pct
                      ? "bg-emerald-700 text-white"
                      : "bg-white text-emerald-800 border border-emerald-200 hover:bg-emerald-100"
                  }`}
                >
                  {pct}%
                </button>
              ))}
            </div>
          </div>
        )}

        {/* WhatsApp Message Preview / Editor */}
        <div>
          <div className="mb-1.5 flex items-center justify-between">
            <span className="text-xs font-bold uppercase tracking-wider text-slate-500">
              WhatsApp Hinglish Copy (Editable)
            </span>
            <span className="text-xs text-slate-500">
              Includes auto-generated UPI deep link
            </span>
          </div>
          <div className="rounded-2xl border border-emerald-200 bg-[#ECE5DD]/55 p-3">
            <textarea
              rows={8}
              value={editableMsg}
              onChange={(e) => setEditableMsg(e.target.value)}
              className="w-full rounded-xl border border-emerald-200/70 bg-white p-3.5 text-sm leading-relaxed text-[#162A45] focus:border-emerald-500 focus:outline-none"
            />
          </div>
        </div>

        {/* Action Buttons */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
          <div className="flex flex-wrap items-center gap-2">
            <a
              href={customWhatsAppUrl}
              target="_blank"
              rel="noreferrer"
              onClick={logReminderSent}
              className="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2.5 text-xs font-bold text-white transition hover:bg-emerald-700"
            >
              <MessageCircle className="h-4 w-4" />
              {t.actions.shareWhatsapp}
            </a>

            <button
              type="button"
              onClick={handleCopyMessage}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-[#FAF8F5] px-4 py-2.5 text-xs font-bold text-[#162A45] hover:bg-[#F3EFE8]"
            >
              {copied ? (
                <>
                  <Check className="h-4 w-4 text-emerald-600" />
                  {t.actions.copied}
                </>
              ) : (
                <>
                  <Copy className="h-4 w-4" />
                  Copy Hinglish Draft
                </>
              )}
            </button>

            <button
              type="button"
              onClick={logReminderSent}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-white px-3.5 py-2.5 text-xs font-semibold text-slate-700 hover:bg-[#FAF8F5]"
            >
              <Send className="h-3.5 w-3.5 text-[#EA580C]" />
              Log Reminder Sent
            </button>
          </div>

          <button
            type="button"
            disabled={busy || settledDone}
            onClick={handleMarkPaid}
            className={`inline-flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold text-white transition ${
              settledDone
                ? "bg-emerald-600"
                : "bg-[#162A45] hover:bg-[#1E3A5F]"
            } disabled:opacity-75`}
          >
            {settledDone ? (
              <>
                <CheckCircle2 className="h-4 w-4" />
                Payment Settled!
              </>
            ) : (
              <>
                <HandCoins className="h-4 w-4 text-emerald-400" />
                {t.actions.markPaid} (₹{formatINR(activeTierObj.payableAmount)})
              </>
            )}
          </button>
        </div>
      </div>

      {/* Right: Live Scannable UPI QR Card */}
      <div className="space-y-4 lg:col-span-4">
        <UpiQrCard
          upiLink={activeTierObj.upiDeepLink}
          merchantName={udhari.merchantName}
          upiId={udhari.merchantUpiId}
          amount={activeTierObj.payableAmount}
          noteLabel={
            activeTierObj.discountPct > 0
              ? `Includes ${activeTierObj.discountPct}% Cash Discount (-₹${formatINR(activeTierObj.discountAmount)})`
              : `Ref: Bill #${udhari.referenceBillNo}`
          }
        />

        <div className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-4 text-xs text-slate-600">
          <p className="font-bold text-[#162A45]">
            Why 3-Tier Cultural Calibration Works
          </p>
          <p className="mt-1 leading-relaxed">
            Indian B2B trade runs on{" "}
            <span className="font-semibold text-[#162A45]">
              vyaparik bharosa
            </span>{" "}
            (trust). Generic robotic alerts hurt 5-year relationships.
            VyaparVoice adapts tone from respectful{" "}
            <em>Pranam</em> to win-win <em>Cash Discount</em> before gating
            dispatch.
          </p>
        </div>
      </div>
    </div>
  );
}
