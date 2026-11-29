"use client";

import React from "react";
import {
  AlertTriangle,
  ArrowDownRight,
  ArrowRight,
  CheckCircle2,
  History,
  MapPin,
  Package,
  Receipt,
  Tag,
} from "lucide-react";
import { formatINR } from "@/lib/i18n";
import { StockLookupResult, UILang } from "@/types/vyapar";

interface StockLookupPanelProps {
  lang: UILang;
  lookup: StockLookupResult;
  onQuickBillParty: (transcript: string) => void;
}

export function StockLookupPanel({
  lang,
  lookup,
  onQuickBillParty,
}: StockLookupPanelProps) {
  const { product, stockStatus, party, lastPartyRate, partyRateHistory, recentMarketLog } =
    lookup;

  const stockPct = Math.min(
    100,
    Math.round((product.stockQty / Math.max(product.reorderLevel * 3, 1)) * 100)
  );

  const statusConfig =
    stockStatus === "CRITICAL"
      ? {
          badge: "bg-red-100 text-red-800",
          bar: "bg-red-500",
          label: lang === "hi" ? "अति कम स्टॉक" : "Critical Stock",
        }
      : stockStatus === "LOW_STOCK"
      ? {
          badge: "bg-amber-100 text-amber-800",
          bar: "bg-amber-500",
          label: lang === "hi" ? "रीऑर्डर अलर्ट" : "Low Stock Alert",
        }
      : {
          badge: "bg-emerald-100 text-emerald-800",
          bar: "bg-emerald-600",
          label: lang === "hi" ? "स्टॉक उपलब्ध" : "Ready in Godown",
        };

  const handleQuickBill = () => {
    const partyCall = party?.name || "Verma Hardware";
    const rate = lastPartyRate?.rate || product.standardRate;
    const cmd = `${partyCall} ko 5 ${product.unitShort} ${product.name} @ ${rate} ka bill banao`;
    onQuickBillParty(cmd);
  };

  return (
    <div className="space-y-4">
      {/* Spoken Countertop Answer Banner */}
      <div className="rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <p className="text-xs font-bold uppercase tracking-wider text-indigo-700">
              {lang === "hi"
                ? "काउंटरटॉप वॉइस उत्तर"
                : "Instant Countertop Voice Answer"}
            </p>
            <p className="mt-1 text-base font-bold text-[#162A45]">
              {lang === "hi" ? lookup.hindiVoiceAnswer : lookup.voiceAnswer}
            </p>
          </div>
          <button
            type="button"
            onClick={handleQuickBill}
            className="inline-flex shrink-0 items-center gap-2 rounded-xl bg-[#162A45] px-4 py-2.5 text-xs font-bold text-white transition hover:bg-[#1E3A5F]"
          >
            <Receipt className="h-4 w-4 text-orange-400" />
            {party && lastPartyRate
              ? `Bill ${party.name.split(" ")[0]} @ ₹${formatINR(lastPartyRate.rate)}`
              : `Create Quick Bill @ ₹${formatINR(product.standardRate)}`}
            <ArrowRight className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      {/* Main Grid: Godown Inventory + Party Historical Rate */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
        {/* Godown Stock Card */}
        <div className="rounded-2xl border border-[#E5E0D8] bg-white p-5 shadow-sm lg:col-span-6">
          <div className="flex items-start justify-between gap-2">
            <div>
              <span className="inline-flex items-center gap-1 rounded-lg bg-[#FAF8F5] px-2.5 py-1 font-mono text-xs font-semibold text-slate-600 border border-[#E5E0D8]">
                SKU: {product.sku} · HSN {product.hsnCode}
              </span>
              <h3 className="mt-2 text-lg font-bold text-[#162A45]">
                {product.name}
              </h3>
              <p className="text-xs text-slate-500">{product.hindiName}</p>
            </div>
            <span
              className={`inline-flex items-center gap-1 rounded-full px-3 py-1 text-xs font-bold ${statusConfig.badge}`}
            >
              {stockStatus === "HEALTHY" ? (
                <CheckCircle2 className="h-3.5 w-3.5" />
              ) : (
                <AlertTriangle className="h-3.5 w-3.5" />
              )}
              {statusConfig.label}
            </span>
          </div>

          <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-3">
            <div className="rounded-xl bg-[#FAF8F5] p-3 border border-[#E5E0D8]">
              <p className="text-[11px] font-semibold uppercase text-slate-500">
                Available Stock
              </p>
              <p className="mt-1 font-mono text-2xl font-bold text-[#162A45]">
                {product.stockQty}
              </p>
              <p className="text-xs text-slate-600">{product.unit}</p>
            </div>
            <div className="rounded-xl bg-[#FAF8F5] p-3 border border-[#E5E0D8]">
              <p className="text-[11px] font-semibold uppercase text-slate-500">
                Standard Rate
              </p>
              <p className="mt-1 font-mono text-2xl font-bold text-[#162A45]">
                ₹{formatINR(product.standardRate)}
              </p>
              <p className="text-xs text-slate-600">
                MRP ₹{formatINR(product.mrp)} · GST {product.gstSlab}%
              </p>
            </div>
            <div className="col-span-2 rounded-xl bg-[#FAF8F5] p-3 border border-[#E5E0D8] sm:col-span-1">
              <p className="text-[11px] font-semibold uppercase text-slate-500">
                Godown Location
              </p>
              <p className="mt-1 flex items-start gap-1 text-sm font-bold text-[#162A45]">
                <MapPin className="mt-0.5 h-4 w-4 shrink-0 text-[#EA580C]" />
                {product.godownRack}
              </p>
              <p className="mt-0.5 font-mono text-[11px] text-slate-500">
                Batch {product.batchNo}
              </p>
            </div>
          </div>

          <div className="mt-4">
            <div className="flex items-center justify-between text-xs text-slate-600">
              <span className="flex items-center gap-1 font-medium">
                <Package className="h-3.5 w-3.5" />
                Godown Stock Buffer
              </span>
              <span>
                Reorder Alert at {product.reorderLevel} {product.unitShort}
              </span>
            </div>
            <div className="mt-1.5 h-2.5 w-full overflow-hidden rounded-full bg-slate-100">
              <div
                className={`h-full rounded-full transition-all ${statusConfig.bar}`}
                style={{ width: `${stockPct}%` }}
              />
            </div>
          </div>
        </div>

        {/* Party Specific Rate History Card */}
        <div className="rounded-2xl border border-[#E5E0D8] bg-white p-5 shadow-sm lg:col-span-6">
          <div className="flex items-center justify-between border-b border-[#F3EFE8] pb-3">
            <div className="flex items-center gap-2">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-orange-50 text-[#EA580C]">
                <Tag className="h-4 w-4" />
              </div>
              <div>
                <p className="text-xs font-bold uppercase tracking-wider text-slate-500">
                  Party-Specific Rate Memory
                </p>
                <h4 className="text-base font-bold text-[#162A45]">
                  {party
                    ? `${party.name} (${party.city})`
                    : "Recent Customer Billing Rates"}
                </h4>
              </div>
            </div>
            {lastPartyRate && (
              <span className="inline-flex items-center gap-1 rounded-full bg-orange-50 px-2.5 py-1 font-mono text-xs font-bold text-[#EA580C]">
                <ArrowDownRight className="h-3.5 w-3.5" />
                {lookup.rateDeltaAmount < 0
                  ? `₹${formatINR(Math.abs(lookup.rateDeltaAmount))} below list`
                  : "Standard Rate"}
              </span>
            )}
          </div>

          {lastPartyRate ? (
            <div className="mt-4 rounded-xl border border-orange-200 bg-orange-50/50 p-3.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <p className="text-xs font-semibold text-slate-600">
                    Last Billed Rate ({lastPartyRate.date} · Inv #
                    {lastPartyRate.invoiceNo})
                  </p>
                  <p className="mt-0.5 font-mono text-2xl font-bold text-[#162A45]">
                    ₹{formatINR(lastPartyRate.rate)}{" "}
                    <span className="text-xs font-normal text-slate-500">
                      / {product.unitShort}
                    </span>
                  </p>
                </div>
                <div className="text-right">
                  <p className="text-xs text-slate-500">Previous Qty</p>
                  <p className="font-mono text-sm font-bold text-[#162A45]">
                    {lastPartyRate.quantity} {lastPartyRate.unit}
                  </p>
                </div>
              </div>
              <p className="mt-1.5 text-xs font-medium text-orange-800">
                Note: {lastPartyRate.note}
              </p>
            </div>
          ) : (
            <div className="mt-4 rounded-xl border border-slate-200 bg-slate-50 p-3 text-xs text-slate-600">
              No party-specific override found — standard dealer rate ₹
              {formatINR(product.standardRate)} applies.
            </div>
          )}

          <div className="mt-4">
            <p className="mb-2 flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-slate-500">
              <History className="h-3.5 w-3.5" />
              Historical Transactions
            </p>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead>
                  <tr className="border-b border-[#E5E0D8] text-slate-500">
                    <th className="py-1.5 font-semibold">Date</th>
                    <th className="py-1.5 font-semibold">Invoice</th>
                    <th className="py-1.5 font-semibold">Party</th>
                    <th className="py-1.5 font-semibold text-right">Qty</th>
                    <th className="py-1.5 font-semibold text-right">Rate</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#F3EFE8]">
                  {(partyRateHistory.length > 0
                    ? partyRateHistory
                    : recentMarketLog
                  ).map((row) => (
                    <tr key={row.id}>
                      <td className="py-2 text-slate-600">{row.date}</td>
                      <td className="py-2 font-mono font-semibold text-[#162A45]">
                        {row.invoiceNo}
                      </td>
                      <td className="py-2 font-medium text-slate-700">
                        {row.partyName}
                      </td>
                      <td className="py-2 text-right font-mono">
                        {row.quantity}
                      </td>
                      <td className="py-2 text-right font-mono font-bold text-[#162A45]">
                        ₹{formatINR(row.rate)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
