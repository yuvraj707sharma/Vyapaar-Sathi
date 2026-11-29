import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "VyaparVoice | व्यापारवॉइस — Voice-First Operating System for Indian MSMEs",
  description:
    "One-breath Hinglish GST invoicing, culturally calibrated Udhari payment recovery with UPI QR, and instant countertop godown stock & party rate lookup.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="min-h-screen bg-[#FAF8F5] text-[#162A45] font-sans">
        {children}
      </body>
    </html>
  );
}
