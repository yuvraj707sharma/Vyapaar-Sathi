import { UILang } from "@/types/vyapar";

export function formatINR(amount: number): string {
  const num = Number.isFinite(amount) ? amount : 0;
  return new Intl.NumberFormat("en-IN", {
    maximumFractionDigits: 2,
    minimumFractionDigits: Math.abs(num % 1) > 0.005 ? 2 : 0,
  }).format(num);
}

export const COPY: Record<
  UILang,
  {
    tagline: string;
    tabs: {
      desk: string;
      udhari: string;
      godown: string;
      bills: string;
    };
    voiceBarTitle: string;
    voiceBarHint: string;
    speakBtn: string;
    listeningBtn: string;
    simulateBtn: string;
    runCommandBtn: string;
    noiseToggle: string;
    presetsLabel: string;
    kpis: {
      overdue: string;
      recovered: string;
      bills: string;
      timeSaved: string;
      parchis: string;
    };
    workflows: {
      invoiceTitle: string;
      invoiceSub: string;
      udhariTitle: string;
      udhariSub: string;
      stockTitle: string;
      stockSub: string;
    };
    actions: {
      saveBill: string;
      savedBill: string;
      shareWhatsapp: string;
      printBill: string;
      copyText: string;
      copied: string;
      markPaid: string;
      resetDemo: string;
    };
  }
> = {
  en: {
    tagline: "Voice-First Operating System for 63M Indian MSMEs",
    tabs: {
      desk: "Voice Command Desk",
      udhari: "Udhari Khata",
      godown: "Godown & Rate Book",
      bills: "Pakka Bills & Challans",
    },
    voiceBarTitle: "Speak or Type in Hinglish — Zero Manual Form Typing",
    voiceBarHint:
      "Works with natural Hinglish commands across GST Billing, Udhari Recovery & Countertop Stock Lookups.",
    speakBtn: "Tap to Speak (Hinglish)",
    listeningBtn: "Listening... Speak Now",
    simulateBtn: "Simulate Mandi Speech",
    runCommandBtn: "Execute Voice Action",
    noiseToggle: "Simulate Mandi Noise & Fillers",
    presetsLabel: "1-Click Hackathon Demo Voice Prompts",
    kpis: {
      overdue: "Pending Udhari Khata",
      recovered: "Recovered Today",
      bills: "Pakka Bills & Challans",
      timeSaved: "Typing Time Saved",
      parchis: "Parchis Digitized",
    },
    workflows: {
      invoiceTitle: "One-Breath GST Invoicing & Challan",
      invoiceSub: "Auto-extracts party, HSN codes, CGST/SGST/IGST & WhatsApp bill",
      udhariTitle: "Culturally Calibrated Udhari Recovery",
      udhariSub: "3-tier Hinglish follow-ups with live scannable UPI QR",
      stockTitle: "Countertop Quick Stock & Rate Lookup",
      stockSub: "Instant godown rack check + customer-specific historical rates",
    },
    actions: {
      saveBill: "Save Pakka Bill & Update Godown",
      savedBill: "Saved to Pakka Khata",
      shareWhatsapp: "Share on WhatsApp",
      printBill: "Print / PDF",
      copyText: "Copy Copy",
      copied: "Copied!",
      markPaid: "Mark Payment Received",
      resetDemo: "Reset Demo Data",
    },
  },
  hi: {
    tagline: "6.3 करोड़ भारतीय व्यापारियों का वॉइस-फर्स्ट ऑपरेटिंग सिस्टम",
    tabs: {
      desk: "वॉइस कमांड डेस्क",
      udhari: "उधारी खाता",
      godown: "गोदाम और रेट बुक",
      bills: "पक्के बिल व चालान",
    },
    voiceBarTitle: "हिंग्लिश में बोलें या लिखें — बिना 20+ कॉलम भरे",
    voiceBarHint:
      "बोलकर तुरंत पक्का GST बिल बनाएं, सम्मानजनक उधारी रिमाइंडर भेजें और गोदाम स्टॉक व पार्टी रेट देखें।",
    speakBtn: "माइक दबाकर बोलें",
    listeningBtn: "सुन रहे हैं... अब बोलें",
    simulateBtn: "मंडी वॉइस सिमुलेट करें",
    runCommandBtn: "वॉइस कमांड चलाएं",
    noiseToggle: "मंडी शोर व फिलर सफाई दिखाएं",
    presetsLabel: "1-क्लिक हैकाथॉन डेमो वॉइस कमांड",
    kpis: {
      overdue: "बकाया उधारी खाता",
      recovered: "आज की वसूली",
      bills: "पक्के बिल व चालान",
      timeSaved: "बचाया गया समय",
      parchis: "पर्चियां डिजिटल हुईं",
    },
    workflows: {
      invoiceTitle: "एक सांस में GST बिल और डिलीवरी चालान",
      invoiceSub: "पार्टी, HSN कोड, CGST/SGST और WhatsApp लिंक स्वतः तैयार",
      udhariTitle: "सम्मानजनक उधारी वसूली इंजन",
      udhariSub: "3-टियर हिंग्लिश संदेश और स्कैन करने योग्य UPI QR कोड",
      stockTitle: "काउंटर पर तुरंत स्टॉक व पिछला रेट",
      stockSub: "गोदाम रैक स्टॉक और ग्राहक का पिछला तय रेट देखें",
    },
    actions: {
      saveBill: "पक्का बिल सेव करें और स्टॉक घटाएं",
      savedBill: "पक्के खाते में सेव हो गया",
      shareWhatsapp: "WhatsApp पर भेजें",
      printBill: "प्रिंट / PDF",
      copyText: "मैसेज कॉपी करें",
      copied: "कॉपी हो गया!",
      markPaid: "पेमेंट प्राप्त दर्ज करें",
      resetDemo: "डेमो डेटा रीसेट करें",
    },
  },
};
