"use client";

import React, { useEffect, useState } from "react";
import {
  Check,
  CheckCircle2,
  Copy,
  FileCheck2,
  MessageCircle,
  Plus,
  Printer,
  Save,
  Trash2,
  Truck,
} from "lucide-react";
import { COPY, formatINR } from "@/lib/i18n";
import {
  Invoice,
  InvoiceItem,
  MerchantProfile,
  Product,
  UILang,
} from "@/types/vyapar";

interface GstInvoicePanelProps {
  lang: UILang;
  invoice: Invoice;
  merchant: MerchantProfile;
  inventory: Product[];
  onSaved: (
    savedInvoice: Invoice,
    updatedInventory: Product[],
    updatedStats: unknown
  ) => void;
}

function recalculateInvoice(
  base: Invoice,
  items: InvoiceItem[],
  withChallan: boolean
): Invoice {
  const isInter = base.supplyType === "INTER_STATE";
  let subTotal = 0;
  let totalCgst = 0;
  let totalSgst = 0;
  let totalIgst = 0;
  let exactTotal = 0;
  let packages = 0;

  const nextItems = items.map((it) => {
    const qty = Math.max(0, Number(it.quantity) || 0);
    const rate = Math.max(0, Number(it.rate) || 0);
    const gstRate = Math.max(0, Number(it.gstRate) || 0);
    const taxableValue = Math.round(qty * rate * 100) / 100;
    const taxAmt = Math.round(taxableValue * gstRate) / 100;
    const cgstAmount = isInter ? 0 : Math.round((taxAmt / 2) * 100) / 100;
    const sgstAmount = isInter
      ? 0
      : Math.round((taxAmt - cgstAmount) * 100) / 100;
    const igstAmount = isInter ? taxAmt : 0;
    const totalAmount =
      Math.round((taxableValue + cgstAmount + sgstAmount + igstAmount) * 100) /
      100;

    subTotal += taxableValue;
    totalCgst += cgstAmount;
    totalSgst += sgstAmount;
    totalIGstSafe(igstAmount);
    exactTotal += totalAmount;
    packages += Math.ceil(qty);

    return {
      ...it,
      quantity: qty,
      rate,
      gstRate,
      taxableValue,
      cgstAmount,
      sgstAmount,
      igstAmount,
      totalAmount,
    };
  });

  function totalIGstSafe(val: number) {
    totalIgst += val;
  }

  const grandTotal = Math.round(exactTotal);
  const roundOff = Math.round((grandTotal - exactTotal) * 100) / 100;

  return {
    ...base,
    items: nextItems,
    subTotal: Math.round(subTotal * 100) / 100,
    totalCgst: Math.round(totalCgst * 100) / 100,
    totalSgst: Math.round(totalSgst * 100) / 100,
    totalIgst: Math.round(totalIgst * 100) / 100,
    totalTax: Math.round((totalCgst + totalSgst + totalIgst) * 100) / 100,
    roundOff,
    grandTotal,
    withChallan,
    challan: withChallan
      ? base.challan || {
          challanNo: "DC-2026-0413",
          challanDate: base.invoiceDate,
          vehicleNo: "RJ-14-GC-5190",
          transporter: "Mandi Express Tempo",
          dispatchFrom: "Vishwakarma Mandi Yard, Jaipur",
          deliveryTo: `${base.partyName} (${base.partyState})`,
          packages,
          status: "READY_FOR_DISPATCH",
        }
      : undefined,
  };
}

export function GstInvoicePanel({
  lang,
  invoice,
  merchant,
  inventory,
  onSaved,
}: GstInvoicePanelProps) {
  const t = COPY[lang];
  const [draft, setDraft] = useState<Invoice>(invoice);
  const [saving, setSaving] = useState(false);
  const [copiedWa, setCopiedWa] = useState(false);
  const [saveSuccessMsg, setSaveSuccessMsg] = useState("");
  const [selectedAddSku, setSelectedAddSku] = useState(
    inventory[0]?.id || ""
  );

  useEffect(() => {
    setDraft(invoice);
    setSaveSuccessMsg("");
  }, [invoice]);

  const updateItemField = (
    idx: number,
    field: "quantity" | "rate" | "gstRate",
    raw: string
  ) => {
    const val = parseFloat(raw);
    const nextItems = draft.items.map((item, i) =>
      i === idx ? { ...item, [field]: Number.isNaN(val) ? 0 : val } : item
    );
    setDraft((prev) => recalculateInvoice(prev, nextItems, prev.withChallan));
  };

  const removeItem = (idx: number) => {
    if (draft.items.length <= 1) return;
    const nextItems = draft.items.filter((_, i) => i !== idx);
    setDraft((prev) => recalculateInvoice(prev, nextItems, prev.withChallan));
  };

  const addProductRow = () => {
    const prod = inventory.find((p) => p.id === selectedAddSku);
    if (!prod) return;
    const newItem: InvoiceItem = {
      productId: prod.id,
      name: prod.name,
      hsnCode: prod.hsnCode,
      quantity: 5,
      unit: prod.unit,
      rate: prod.standardRate,
      taxableValue: 5 * prod.standardRate,
      gstRate: prod.gstSlab,
      cgstAmount: 0,
      sgstAmount: 0,
      igstAmount: 0,
      totalAmount: 0,
      stockAfter: Math.max(0, prod.stockQty - 5),
    };
    setDraft((prev) =>
      recalculateInvoice(prev, [...prev.items, newItem], prev.withChallan)
    );
  };

  const toggleChallan = () => {
    setDraft((prev) =>
      recalculateInvoice(prev, prev.items, !prev.withChallan)
    );
  };

  const handleSaveBill = async () => {
    setSaving(true);
    setSaveSuccessMsg("");
    try {
      const res = await fetch("/api/v1/invoices", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(draft),
      });
      if (res.ok) {
        const data = await res.json();
        setDraft(data.invoice);
        setSaveSuccessMsg(
          lang === "hi"
            ? `पक्का बिल #${data.invoice.invoiceNo} सेव हुआ और गोदाम स्टॉक अपडेट हो गया!`
            : `Pakka Bill #${data.invoice.invoiceNo} saved & godown stock updated!`
        );
        onSaved(data.invoice, data.inventory, data.stats);
      }
    } finally {
      setSaving(false);
    }
  };

  const copyWhatsAppSummary = async () => {
    const summaryText =
      draft.whatsappShareText ||
      `GST Tax Invoice #${draft.invoiceNo} for ${draft.partyName} — Total ₹${formatINR(draft.grandTotal)}`;
    try {
      await navigator.clipboard.writeText(summaryText);
      setCopiedWa(true);
      setTimeout(() => setCopiedWa(false), 1800);
    } catch {
      // ignore clipboard errors
    }
  };

  const waHref =
    draft.whatsappShareLink ||
    `https://wa.me/${draft.partyPhone}?text=${encodeURIComponent(
      draft.whatsappShareText ||
        `GST Invoice #${draft.invoiceNo} Total: ₹${formatINR(draft.grandTotal)}`
    )}`;

  return (
    <div className="space-y-4">
      <div className="print-surface rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm sm:p-6">
        {/* Invoice Header */}
        <div className="flex flex-col gap-4 border-b border-[#E5E0D8] pb-4 md:flex-row md:items-start md:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-bold text-emerald-700">
                <FileCheck2 className="h-3.5 w-3.5" />
                GST Tax Invoice
              </span>
              <span className="rounded-full bg-slate-100 px-2.5 py-1 font-mono text-xs font-semibold text-slate-700">
                {draft.supplyType === "INTER_STATE"
                  ? "Inter-State (IGST)"
                  : "Intra-State (CGST + SGST)"}
              </span>
              <span
                className={`rounded-full px-2.5 py-1 text-xs font-bold ${
                  draft.status === "SAVED"
                    ? "bg-emerald-600 text-white"
                    : "bg-amber-100 text-amber-800"
                }`}
              >
                {draft.status === "SAVED" ? "SAVED PAKKA BILL" : "VOICE DRAFT"}
              </span>
            </div>
            <h3 className="mt-2 text-xl font-bold text-[#162A45]">
              {merchant.name}
            </h3>
            <p className="text-xs text-slate-500">{merchant.address}</p>
            <p className="mt-0.5 font-mono text-xs font-semibold text-slate-600">
              GSTIN: {merchant.gstin} · UPI: {merchant.upiId}
            </p>
          </div>

          <div className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-3.5 text-left md:min-w-[260px] md:text-right">
            <p className="font-mono text-xs font-semibold text-slate-500">
              BILL NO & DATE
            </p>
            <p className="font-mono text-lg font-bold text-[#162A45]">
              #{draft.invoiceNo}
            </p>
            <p className="text-xs text-slate-600">
              Date: {draft.invoiceDate} · Due: {draft.dueDate}
            </p>
            <div className="mt-2 border-t border-[#E5E0D8] pt-2">
              <p className="text-[11px] font-bold uppercase text-slate-500">
                Billed To
              </p>
              <p className="text-sm font-bold text-[#162A45]">
                {draft.partyName}
              </p>
              <p className="font-mono text-[11px] text-slate-600">
                GSTIN: {draft.partyGstin} ({draft.partyState})
              </p>
            </div>
          </div>
        </div>

        {/* Editable Line Items Table */}
        <div className="mt-4 overflow-x-auto">
          <table className="w-full min-w-[720px] text-left text-xs">
            <thead>
              <tr className="border-b border-[#E5E0D8] bg-[#FAF8F5] text-[11px] font-bold uppercase tracking-wider text-slate-600">
                <th className="rounded-l-lg px-3 py-2.5">Item Description</th>
                <th className="px-2 py-2.5">HSN</th>
                <th className="px-2 py-2.5 text-right">Qty</th>
                <th className="px-2 py-2.5 text-right">Rate (₹)</th>
                <th className="px-2 py-2.5 text-right">Taxable (₹)</th>
                <th className="px-2 py-2.5 text-right">GST %</th>
                <th className="px-2 py-2.5 text-right">
                  {draft.supplyType === "INTER_STATE"
                    ? "IGST (₹)"
                    : "CGST+SGST (₹)"}
                </th>
                <th className="px-3 py-2.5 text-right">Total (₹)</th>
                <th className="no-print rounded-r-lg px-2 py-2.5 text-center">
                  Edit
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[#F3EFE8]">
              {draft.items.map((item, idx) => (
                <tr key={`${item.productId}-${idx}`} className="hover:bg-[#FAF8F5]/60">
                  <td className="px-3 py-3">
                    <p className="font-bold text-[#162A45]">{item.name}</p>
                    <p className="text-[11px] text-slate-500">
                      Unit: {item.unit} · Post-bill stock:{" "}
                      <span className="font-mono font-semibold">
                        {item.stockAfter}
                      </span>
                    </p>
                  </td>
                  <td className="px-2 py-3 font-mono font-semibold text-slate-600">
                    {item.hsnCode}
                  </td>
                  <td className="px-2 py-3 text-right">
                    <input
                      type="number"
                      min={1}
                      value={item.quantity}
                      disabled={draft.status === "SAVED"}
                      onChange={(e) =>
                        updateItemField(idx, "quantity", e.target.value)
                      }
                      className="w-16 rounded-lg border border-[#D9D2C7] bg-white px-2 py-1 text-right font-mono font-bold text-[#162A45] disabled:bg-slate-50"
                    />
                  </td>
                  <td className="px-2 py-3 text-right">
                    <input
                      type="number"
                      min={1}
                      value={item.rate}
                      disabled={draft.status === "SAVED"}
                      onChange={(e) =>
                        updateItemField(idx, "rate", e.target.value)
                      }
                      className="w-20 rounded-lg border border-[#D9D2C7] bg-white px-2 py-1 text-right font-mono font-bold text-[#162A45] disabled:bg-slate-50"
                    />
                  </td>
                  <td className="px-2 py-3 text-right font-mono font-medium text-slate-700">
                    ₹{formatINR(item.taxableValue)}
                  </td>
                  <td className="px-2 py-3 text-right">
                    <select
                      value={item.gstRate}
                      disabled={draft.status === "SAVED"}
                      onChange={(e) =>
                        updateItemField(idx, "gstRate", e.target.value)
                      }
                      className="rounded-lg border border-[#D9D2C7] bg-white px-1.5 py-1 font-mono font-semibold text-[#162A45] disabled:bg-slate-50"
                    >
                      {[0, 5, 12, 18, 28].map((slab) => (
                        <option key={slab} value={slab}>
                          {slab}%
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className="px-2 py-3 text-right font-mono text-slate-600">
                    {draft.supplyType === "INTER_STATE"
                      ? `₹${formatINR(item.igstAmount)}`
                      : `₹${formatINR(item.cgstAmount)} + ₹${formatINR(item.sgstAmount)}`}
                  </td>
                  <td className="px-3 py-3 text-right font-mono text-sm font-bold text-[#162A45]">
                    ₹{formatINR(item.totalAmount)}
                  </td>
                  <td className="no-print px-2 py-3 text-center">
                    {draft.items.length > 1 && draft.status !== "SAVED" && (
                      <button
                        type="button"
                        onClick={() => removeItem(idx)}
                        className="rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
                        title="Remove line item"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* Add Extra Item + Challan Toggle */}
        {draft.status !== "SAVED" && (
          <div className="no-print mt-3 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-dashed border-[#D9D2C7] bg-[#FAF8F5] p-3">
            <div className="flex flex-wrap items-center gap-2">
              <select
                value={selectedAddSku}
                onChange={(e) => setSelectedAddSku(e.target.value)}
                className="rounded-xl border border-[#D9D2C7] bg-white px-3 py-1.5 text-xs font-medium text-[#162A45]"
              >
                {inventory.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} (₹{formatINR(p.standardRate)})
                  </option>
                ))}
              </select>
              <button
                type="button"
                onClick={addProductRow}
                className="inline-flex items-center gap-1 rounded-xl border border-[#D9D2C7] bg-white px-3 py-1.5 text-xs font-bold text-[#162A45] hover:bg-[#F3EFE8]"
              >
                <Plus className="h-3.5 w-3.5 text-[#EA580C]" />
                Add Item
              </button>
            </div>

            <label className="inline-flex cursor-pointer items-center gap-2 text-xs font-bold text-[#162A45]">
              <input
                type="checkbox"
                checked={draft.withChallan}
                onChange={toggleChallan}
                className="h-4 w-4 rounded accent-[#EA580C]"
              />
              <Truck className="h-4 w-4 text-[#EA580C]" />
              Include Delivery Challan
            </label>
          </div>
        )}

        {/* Totals + Delivery Challan Strip */}
        <div className="mt-5 grid grid-cols-1 gap-4 lg:grid-cols-12">
          <div className="space-y-3 lg:col-span-7">
            {draft.withChallan && draft.challan && (
              <div className="rounded-2xl border border-purple-200 bg-purple-50/60 p-4">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <Truck className="h-4 w-4 text-purple-700" />
                    <span className="text-xs font-bold uppercase tracking-wider text-purple-800">
                      Delivery Challan #{draft.challan.challanNo}
                    </span>
                  </div>
                  <span className="rounded-full bg-purple-100 px-2.5 py-0.5 font-mono text-[11px] font-bold text-purple-800">
                    {draft.challan.packages} Total Pkgs
                  </span>
                </div>
                <div className="mt-2 grid grid-cols-1 gap-1.5 text-xs text-slate-700 sm:grid-cols-2">
                  <p>
                    <span className="font-semibold">Vehicle:</span>{" "}
                    {draft.challan.vehicleNo}
                  </p>
                  <p>
                    <span className="font-semibold">Transporter:</span>{" "}
                    {draft.challan.transporter}
                  </p>
                  <p className="sm:col-span-2">
                    <span className="font-semibold">Dispatch To:</span>{" "}
                    {draft.challan.deliveryTo}
                  </p>
                </div>
              </div>
            )}

            <div className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-3.5 text-xs">
              <p className="font-semibold text-slate-500">
                Amount Chargeable (in words)
              </p>
              <p className="mt-0.5 font-bold text-[#162A45]">
                INR {draft.amountInWords}
              </p>
              <p className="mt-2 text-[11px] text-slate-500">
                GSTR-1 Ready · HSN Summary Verified · Voice Transcript: &ldquo;
                {draft.voiceSourceSummary}&rdquo;
              </p>
            </div>
          </div>

          <div className="rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-4 lg:col-span-5">
            <div className="space-y-2 text-xs">
              <div className="flex justify-between text-slate-600">
                <span>Taxable Subtotal</span>
                <span className="font-mono font-semibold text-[#162A45]">
                  ₹{formatINR(draft.subTotal)}
                </span>
              </div>
              {draft.supplyType === "INTER_STATE" ? (
                <div className="flex justify-between text-slate-600">
                  <span>IGST Output</span>
                  <span className="font-mono font-semibold text-[#162A45]">
                    ₹{formatINR(draft.totalIgst)}
                  </span>
                </div>
              ) : (
                <>
                  <div className="flex justify-between text-slate-600">
                    <span>CGST Output</span>
                    <span className="font-mono font-semibold text-[#162A45]">
                      ₹{formatINR(draft.totalCgst)}
                    </span>
                  </div>
                  <div className="flex justify-between text-slate-600">
                    <span>SGST Output</span>
                    <span className="font-mono font-semibold text-[#162A45]">
                      ₹{formatINR(draft.totalSgst)}
                    </span>
                  </div>
                </>
              )}
              <div className="flex justify-between text-slate-500">
                <span>Round Off</span>
                <span className="font-mono">
                  {draft.roundOff >= 0 ? "+" : ""}₹{draft.roundOff.toFixed(2)}
                </span>
              </div>
              <div className="flex items-baseline justify-between border-t border-[#D9D2C7] pt-2.5">
                <span className="text-sm font-bold text-[#162A45]">
                  Grand Total
                </span>
                <span className="font-mono text-2xl font-extrabold text-[#162A45]">
                  ₹{formatINR(draft.grandTotal)}
                </span>
              </div>
            </div>
          </div>
        </div>

        {/* Action Bar */}
        <div className="no-print mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[#F3EFE8] pt-4">
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={handleSaveBill}
              disabled={saving || draft.status === "SAVED"}
              className={`inline-flex items-center gap-2 rounded-xl px-4 py-2.5 text-xs font-bold text-white transition ${
                draft.status === "SAVED"
                  ? "bg-emerald-600"
                  : "bg-[#EA580C] hover:bg-[#DC4F08]"
              } disabled:opacity-80`}
            >
              {draft.status === "SAVED" ? (
                <>
                  <CheckCircle2 className="h-4 w-4" />
                  {t.actions.savedBill}
                </>
              ) : (
                <>
                  <Save className="h-4 w-4" />
                  {saving ? "Saving..." : t.actions.saveBill}
                </>
              )}
            </button>

            <a
              href={waHref}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-2 rounded-xl bg-emerald-600 px-4 py-2.5 text-xs font-bold text-white transition hover:bg-emerald-700"
            >
              <MessageCircle className="h-4 w-4" />
              {t.actions.shareWhatsapp}
            </a>

            <button
              type="button"
              onClick={copyWhatsAppSummary}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-[#FAF8F5] px-3.5 py-2.5 text-xs font-semibold text-[#162A45] hover:bg-[#F3EFE8]"
            >
              {copiedWa ? (
                <>
                  <Check className="h-3.5 w-3.5 text-emerald-600" />
                  {t.actions.copied}
                </>
              ) : (
                <>
                  <Copy className="h-3.5 w-3.5" />
                  Copy WhatsApp Bill
                </>
              )}
            </button>
          </div>

          <button
            type="button"
            onClick={() => window.print()}
            className="inline-flex items-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-white px-3.5 py-2.5 text-xs font-bold text-[#162A45] hover:bg-[#FAF8F5]"
          >
            <Printer className="h-4 w-4" />
            {t.actions.printBill}
          </button>
        </div>

        {saveSuccessMsg && (
          <div className="no-print mt-3 rounded-xl border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-xs font-bold text-emerald-800">
            ✅ {saveSuccessMsg}
          </div>
        )}
      </div>
    </div>
  );
}
