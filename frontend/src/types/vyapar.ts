export type UILang = "en" | "hi";

export type VoiceIntent = "GST_INVOICE" | "UDHARI_REMINDER" | "STOCK_RATE_LOOKUP";

export interface MerchantProfile {
  name: string;
  hindiName: string;
  gstin: string;
  upiId: string;
  phone: string;
  address: string;
  state: string;
  stateCode: string;
  city: string;
  bankName: string;
  accountRef: string;
}

export interface Party {
  id: string;
  name: string;
  displayAlias: string;
  aliases: string[];
  phone: string;
  gstin: string;
  state: string;
  stateCode: string;
  city: string;
  creditLimit: number;
  outstanding: number;
  overdueDays: number;
  lastBillNo: string;
  lastBillDate: string;
  relationship: string;
  preferredLang: string;
}

export interface Product {
  id: string;
  sku: string;
  name: string;
  hindiName: string;
  aliases: string[];
  category: string;
  hsnCode: string;
  gstSlab: number;
  unit: string;
  unitShort: string;
  godownRack: string;
  stockQty: number;
  reorderLevel: number;
  standardRate: number;
  mrp: number;
  batchNo: string;
}

export interface RateHistoryEntry {
  id: string;
  partyId: string;
  partyName: string;
  productId: string;
  invoiceNo: string;
  date: string;
  quantity: number;
  unit: string;
  rate: number;
  gstSlab: number;
  note: string;
}

export interface InvoiceItem {
  productId: string;
  name: string;
  hsnCode: string;
  quantity: number;
  unit: string;
  rate: number;
  taxableValue: number;
  gstRate: number;
  cgstAmount: number;
  sgstAmount: number;
  igstAmount: number;
  totalAmount: number;
  stockAfter: number;
}

export interface DeliveryChallan {
  challanNo: string;
  challanDate: string;
  vehicleNo: string;
  transporter: string;
  dispatchFrom: string;
  deliveryTo: string;
  packages: number;
  status: string;
}

export interface Invoice {
  id: string;
  invoiceNo: string;
  invoiceDate: string;
  dueDate: string;
  partyId: string;
  partyName: string;
  partyGstin: string;
  partyPhone: string;
  partyState: string;
  partyStateCode: string;
  supplyType: "INTRA_STATE" | "INTER_STATE";
  items: InvoiceItem[];
  subTotal: number;
  totalCgst: number;
  totalSgst: number;
  totalIgst: number;
  totalTax: number;
  roundOff: number;
  grandTotal: number;
  amountInWords: string;
  withChallan: boolean;
  challan?: DeliveryChallan;
  whatsappShareText: string;
  whatsappShareLink: string;
  upiDeepLink: string;
  status: string;
  voiceSourceSummary: string;
  createdAt: string;
}

export interface UdhariTierCopy {
  tier: number;
  slug: string;
  title: string;
  hindiTitle: string;
  toneBadge: string;
  discountPct: number;
  discountAmount: number;
  payableAmount: number;
  message: string;
  upiDeepLink: string;
  whatsappShareLink: string;
}

export interface UdhariReminderPayload {
  partyId: string;
  partyName: string;
  partyDisplayName: string;
  partyPhone: string;
  city: string;
  relationship: string;
  originalAmount: number;
  ledgerBalance: number;
  overdueDays: number;
  referenceBillNo: string;
  lastBillDate: string;
  merchantUpiId: string;
  merchantName: string;
  recommendedTier: number;
  tiers: UdhariTierCopy[];
}

export interface StockLookupResult {
  product: Product;
  stockStatus: "HEALTHY" | "LOW_STOCK" | "CRITICAL";
  party?: Party;
  lastPartyRate?: RateHistoryEntry;
  partyRateHistory: RateHistoryEntry[];
  recentMarketLog: RateHistoryEntry[];
  rateDeltaAmount: number;
  rateDeltaPct: number;
  voiceAnswer: string;
  hindiVoiceAnswer: string;
}

export interface ExtractedEntity {
  label: string;
  value: string;
  kind: "party" | "item" | "gst" | "challan" | "amount" | "intent";
}

export interface VoiceTelemetry {
  engineMode: string;
  rawTranscript: string;
  cleanedTranscript: string;
  noiseSuppressed: boolean;
  fillersRemoved: string[];
  latencyMs: number;
  confidence: number;
  detectedLanguage: string;
  extractedEntities: ExtractedEntity[];
  manualFieldsSaved: number;
  estimatedTimeSaved: string;
}

export interface VoiceProcessResponse {
  intent: VoiceIntent;
  summary: string;
  hindiSummary: string;
  telemetry: VoiceTelemetry;
  invoice?: Invoice;
  udhari?: UdhariReminderPayload;
  stockLookup?: StockLookupResult;
  suggestedNext: string[];
}

export interface VoicePreset {
  id: string;
  workflowTag: string;
  title: string;
  hindiTitle: string;
  transcript: string;
  noisyVariant: string;
  expectedFocus: string;
}

export interface ActivityLog {
  id: string;
  timestamp: string;
  intent: string;
  title: string;
  detail: string;
  amountLabel: string;
}

export interface DashboardStats {
  totalOverdueUdhari: number;
  recoveredToday: number;
  invoicesGenerated: number;
  challansIssued: number;
  lowStockCount: number;
  minutesSavedToday: number;
  manualFieldsBypassed: number;
  parchisDigitized: number;
}

export interface DashboardSnapshot {
  merchant: MerchantProfile;
  engineMode: string;
  zeroKeyMode: boolean;
  cloudConfigured: Record<string, boolean>;
  stats: DashboardStats;
  presets: VoicePreset[];
  parties: Party[];
  inventory: Product[];
  invoices: Invoice[];
  rateHistory: RateHistoryEntry[];
  activities: ActivityLog[];
}
