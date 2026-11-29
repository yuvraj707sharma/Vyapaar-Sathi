"use client";

import React, { useEffect, useState } from "react";
import QRCode from "qrcode";
import { Check, Copy, ExternalLink, QrCode, ShieldCheck } from "lucide-react";
import { formatINR } from "@/lib/i18n";

interface UpiQrCardProps {
  upiLink: string;
  merchantName: string;
  upiId: string;
  amount: number;
  noteLabel?: string;
}

export function UpiQrCard({
  upiLink,
  merchantName,
  upiId,
  amount,
  noteLabel,
}: UpiQrCardProps) {
  const [qrDataUrl, setQrDataUrl] = useState<string>("");
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    let active = true;
    QRCode.toDataURL(upiLink, {
      width: 240,
      margin: 2,
      color: {
        dark: "#162A45",
        light: "#FFFFFF",
      },
    })
      .then((url) => {
        if (active) setQrDataUrl(url);
      })
      .catch(() => {
        if (active) setQrDataUrl("");
      });
    return () => {
      active = false;
    };
  }, [upiLink]);

  const handleCopyUpi = async () => {
    try {
      await navigator.clipboard.writeText(upiLink);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // Clipboard may be blocked in non-HTTPS contexts
    }
  };

  return (
    <div className="rounded-2xl border border-[#E5E0D8] bg-white p-4 shadow-sm">
      <div className="flex items-center justify-between border-b border-[#F3EFE8] pb-3">
        <div className="flex items-center gap-2">
          <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
            <QrCode className="h-4 w-4" />
          </div>
          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
              Instant BHIM / UPI QR
            </p>
            <p className="text-sm font-bold text-[#162A45]">{merchantName}</p>
          </div>
        </div>
        <span className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700">
          <ShieldCheck className="h-3.5 w-3.5" />
          NPCI Verified
        </span>
      </div>

      <div className="my-4 flex flex-col items-center">
        <div className="rounded-2xl border-2 border-dashed border-[#D8D1C5] bg-[#FAF8F5] p-3">
          {qrDataUrl ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={qrDataUrl}
              alt={`UPI QR for ₹${formatINR(amount)}`}
              className="h-44 w-44 rounded-lg bg-white"
            />
          ) : (
            <div className="flex h-44 w-44 items-center justify-center rounded-lg bg-white text-xs text-slate-400">
              Generating QR...
            </div>
          )}
        </div>
        <div className="mt-3 text-center">
          <p className="font-mono text-2xl font-bold text-[#162A45]">
            ₹{formatINR(amount)}
          </p>
          <p className="mt-0.5 font-mono text-xs text-slate-500">{upiId}</p>
          {noteLabel && (
            <p className="mt-1 text-xs text-slate-500">{noteLabel}</p>
          )}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-2">
        <button
          type="button"
          onClick={handleCopyUpi}
          className="inline-flex items-center justify-center gap-1.5 rounded-xl border border-[#E5E0D8] bg-[#FAF8F5] px-3 py-2 text-xs font-semibold text-[#162A45] transition hover:bg-[#F3EFE8]"
        >
          {copied ? (
            <>
              <Check className="h-3.5 w-3.5 text-emerald-600" />
              Copied UPI
            </>
          ) : (
            <>
              <Copy className="h-3.5 w-3.5" />
              Copy UPI Link
            </>
          )}
        </button>
        <a
          href={upiLink}
          className="inline-flex items-center justify-center gap-1.5 rounded-xl bg-[#162A45] px-3 py-2 text-xs font-semibold text-white transition hover:bg-[#1E3A5F]"
        >
          <ExternalLink className="h-3.5 w-3.5" />
          Open UPI App
        </a>
      </div>
    </div>
  );
}
