"use client";

import React, { useRef, useState } from "react";
import {
  AudioLines,
  CheckCircle2,
  Cpu,
  Mic,
  MicOff,
  Send,
  Sparkles,
  Volume2,
  Waves,
} from "lucide-react";
import { COPY } from "@/lib/i18n";
import { UILang, VoicePreset, VoiceTelemetry } from "@/types/vyapar";

interface SpeechRecognitionAlternative {
  transcript: string;
}

interface SpeechRecognitionResult {
  0: SpeechRecognitionAlternative;
  isFinal: boolean;
}

interface SpeechRecognitionEvent extends Event {
  results: ArrayLike<SpeechRecognitionResult>;
}

interface SpeechRecognitionInstance extends EventTarget {
  lang: string;
  interimResults: boolean;
  continuous: boolean;
  start: () => void;
  stop: () => void;
  onresult: ((ev: SpeechRecognitionEvent) => void) | null;
  onerror: ((ev: Event) => void) | null;
  onend: (() => void) | null;
}

interface WindowWithSpeech extends Window {
  SpeechRecognition?: new () => SpeechRecognitionInstance;
  webkitSpeechRecognition?: new () => SpeechRecognitionInstance;
}

interface VoiceCommandBarProps {
  lang: UILang;
  transcript: string;
  onTranscriptChange: (val: string) => void;
  presets: VoicePreset[];
  activePresetId: string | null;
  onSelectPreset: (preset: VoicePreset, useNoisy: boolean) => void;
  onExecute: (textOverride?: string) => void;
  loading: boolean;
  telemetry?: VoiceTelemetry;
  zeroKeyMode: boolean;
}

const WAVE_BARS = [35, 65, 90, 50, 80, 95, 60, 40, 85, 70, 55, 92, 48, 76, 58, 42];

export function VoiceCommandBar({
  lang,
  transcript,
  onTranscriptChange,
  presets,
  activePresetId,
  onSelectPreset,
  onExecute,
  loading,
  telemetry,
  zeroKeyMode,
}: VoiceCommandBarProps) {
  const t = COPY[lang];
  const [listening, setListening] = useState(false);
  const [simulateNoise, setSimulateNoise] = useState(false);
  const [micNote, setMicNote] = useState<string>("");
  const recognitionRef = useRef<SpeechRecognitionInstance | null>(null);

  const startOrStopMic = async () => {
    if (listening) {
      recognitionRef.current?.stop();
      setListening(false);
      return;
    }

    const w = window as unknown as WindowWithSpeech;
    const SpeechRec = w.SpeechRecognition || w.webkitSpeechRecognition;

    if (!SpeechRec) {
      // Zero-key & browser-mic fallback simulation
      setListening(true);
      setMicNote(
        lang === "hi"
          ? "ब्राउज़र माइक उपलब्ध नहीं — सिमुलेटेड मंडी वॉइस चल रही है..."
          : "Live mic unavailable in this browser — simulating Wispr Hinglish capture..."
      );
      const target = presets[0];
      setTimeout(() => {
        setListening(false);
        setMicNote("");
        if (target) {
          onSelectPreset(target, simulateNoise);
        }
      }, 950);
      return;
    }

    try {
      const rec = new SpeechRec();
      rec.lang = lang === "hi" ? "hi-IN" : "en-IN";
      rec.interimResults = true;
      rec.continuous = false;
      recognitionRef.current = rec;

      let latest = "";
      rec.onresult = (ev) => {
        const items: string[] = [];
        for (let i = 0; i < ev.results.length; i++) {
          items.push(ev.results[i][0].transcript);
        }
        latest = items.join(" ").trim();
        if (latest) {
          onTranscriptChange(latest);
        }
      };

      rec.onerror = () => {
        setListening(false);
        setMicNote(
          lang === "hi"
            ? "माइक एक्सेस नहीं मिला — नीचे 1-क्लिक वॉइस प्रीसेट उपयोग करें।"
            : "Mic permission unavailable — use 1-Click Voice Presets or type Hinglish below."
        );
      };

      rec.onend = () => {
        setListening(false);
        if (latest.trim()) {
          onExecute(latest.trim());
        }
      };

      setMicNote("");
      setListening(true);
      rec.start();
    } catch {
      setListening(false);
    }
  };

  const simulateASRRelay = async () => {
    const preset =
      presets.find((p) => p.id === activePresetId) || presets[0];
    if (!preset) return;
    setListening(true);
    try {
      const res = await fetch("/api/v1/voice/transcribe", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          presetId: preset.id,
          simulateMandi: simulateNoise,
        }),
      });
      if (res.ok) {
        const data = await res.json();
        const text = simulateNoise ? data.rawNoisySpeech : data.transcript;
        onTranscriptChange(text);
        onExecute(text);
      }
    } finally {
      setListening(false);
    }
  };

  return (
    <section className="no-print rounded-3xl border border-[#E5E0D8] bg-white p-5 shadow-sm">
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-orange-50 px-3 py-1 text-xs font-bold text-[#EA580C]">
              <Waves className="h-3.5 w-3.5" />
              Wispr-Style Hinglish Voice OS
            </span>
            <span className="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700">
              <Cpu className="h-3 w-3 text-emerald-600" />
              {zeroKeyMode
                ? "Zero-Secret-Key Local Engine"
                : "Hybrid Cloud Relay"}
            </span>
          </div>
          <h2 className="mt-2 text-lg font-bold text-[#162A45] sm:text-xl">
            {t.voiceBarTitle}
          </h2>
          <p className="text-xs text-slate-500 sm:text-sm">{t.voiceBarHint}</p>
        </div>

        <label className="inline-flex cursor-pointer items-center gap-2 self-start rounded-xl border border-[#E5E0D8] bg-[#FAF8F5] px-3 py-2 text-xs font-medium text-slate-700 lg:self-center">
          <input
            type="checkbox"
            checked={simulateNoise}
            onChange={(e) => setSimulateNoise(e.target.checked)}
            className="h-4 w-4 rounded border-slate-300 accent-[#EA580C]"
          />
          {t.noiseToggle}
        </label>
      </div>

      {/* Main Voice Input Row */}
      <div className="mt-4 flex flex-col gap-3 md:flex-row md:items-stretch">
        <button
          type="button"
          onClick={startOrStopMic}
          className={`flex items-center justify-center gap-2.5 rounded-2xl px-5 py-3.5 text-sm font-bold text-white shadow-sm transition md:min-w-[230px] ${
            listening
              ? "bg-red-600 ring-4 ring-red-100"
              : "bg-gradient-to-r from-[#EA580C] to-[#F97316] hover:brightness-105"
          }`}
        >
          {listening ? (
            <>
              <MicOff className="h-5 w-5 animate-pulse" />
              <span>{t.listeningBtn}</span>
            </>
          ) : (
            <>
              <Mic className="h-5 w-5" />
              <span>{t.speakBtn}</span>
            </>
          )}
        </button>

        <div className="relative flex flex-1 items-center rounded-2xl border border-[#D9D2C7] bg-[#FAF8F5] px-4 py-2 focus-within:border-[#EA580C] focus-within:bg-white focus-within:ring-2 focus-within:ring-orange-100">
          {listening && (
            <div className="mr-3 flex h-7 items-center gap-0.5">
              {WAVE_BARS.map((h, idx) => (
                <span
                  key={idx}
                  style={{
                    height: `${h}%`,
                    animationDelay: `${idx * 65}ms`,
                  }}
                  className="animate-voice-bar w-1 rounded-full bg-[#EA580C]"
                />
              ))}
            </div>
          )}
          <input
            type="text"
            value={transcript}
            onChange={(e) => onTranscriptChange(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && transcript.trim()) {
                onExecute();
              }
            }}
            placeholder="e.g. Ramesh traders ko 25 carton Fortune oil aur 10 bori basmati rice ka bill banao 5% GST pe with delivery challan."
            className="w-full bg-transparent text-sm font-medium text-[#162A45] placeholder:text-slate-400 focus:outline-none"
          />
        </div>

        <div className="flex gap-2">
          <button
            type="button"
            onClick={simulateASRRelay}
            disabled={loading}
            title="Simulate noisy counter audio -> Wispr ASR cleanup"
            className="inline-flex items-center justify-center gap-1.5 rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] px-4 py-3 text-xs font-semibold text-[#162A45] transition hover:bg-[#F3EFE8] disabled:opacity-50"
          >
            <Volume2 className="h-4 w-4 text-[#EA580C]" />
            <span className="hidden sm:inline">{t.simulateBtn}</span>
          </button>
          <button
            type="button"
            onClick={() => onExecute()}
            disabled={loading || !transcript.trim()}
            className="inline-flex items-center justify-center gap-2 rounded-2xl bg-[#162A45] px-5 py-3 text-sm font-bold text-white transition hover:bg-[#1E3A5F] disabled:opacity-50"
          >
            {loading ? (
              <AudioLines className="h-4 w-4 animate-spin" />
            ) : (
              <Send className="h-4 w-4" />
            )}
            <span>{t.runCommandBtn}</span>
          </button>
        </div>
      </div>

      {micNote && (
        <p className="mt-2 text-xs font-medium text-amber-700">{micNote}</p>
      )}

      {/* 1-Click Hackathon Demo Presets */}
      <div className="mt-4">
        <p className="mb-2 flex items-center gap-1.5 text-xs font-bold uppercase tracking-wider text-slate-500">
          <Sparkles className="h-3.5 w-3.5 text-[#EA580C]" />
          {t.presetsLabel}
        </p>
        <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 xl:grid-cols-4">
          {presets.map((preset) => {
            const isActive = preset.id === activePresetId;
            return (
              <button
                key={preset.id}
                type="button"
                onClick={() => onSelectPreset(preset, simulateNoise)}
                className={`group rounded-2xl border p-3 text-left transition ${
                  isActive
                    ? "border-[#EA580C] bg-orange-50/70 shadow-sm"
                    : "border-[#E5E0D8] bg-[#FAF8F5] hover:border-[#D4CBC0] hover:bg-white"
                }`}
              >
                <span className="text-[11px] font-bold uppercase tracking-wide text-[#EA580C]">
                  {preset.workflowTag}
                </span>
                <p className="mt-0.5 text-sm font-bold text-[#162A45]">
                  {lang === "hi" ? preset.hindiTitle : preset.title}
                </p>
                <p className="mt-1 line-clamp-2 text-xs text-slate-500">
                  &ldquo;{preset.transcript}&rdquo;
                </p>
              </button>
            );
          })}
        </div>
      </div>

      {/* Live Voice Pipeline Telemetry */}
      {telemetry && (
        <div className="mt-4 rounded-2xl border border-[#E5E0D8] bg-[#FAF8F5] p-3">
          <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
            <div className="flex flex-wrap items-center gap-2">
              <span className="inline-flex items-center gap-1 rounded-lg bg-emerald-100 px-2 py-0.5 font-semibold text-emerald-800">
                <CheckCircle2 className="h-3.5 w-3.5" />
                {telemetry.detectedLanguage}
              </span>
              <span className="rounded-lg bg-white px-2 py-0.5 font-mono text-slate-600 border border-[#E5E0D8]">
                {telemetry.latencyMs} ms NLU
              </span>
              <span className="rounded-lg bg-white px-2 py-0.5 font-medium text-slate-700 border border-[#E5E0D8]">
                {telemetry.manualFieldsSaved} manual fields skipped
              </span>
              {telemetry.noiseSuppressed && telemetry.fillersRemoved?.length > 0 && (
                <span className="rounded-lg bg-amber-100 px-2 py-0.5 font-medium text-amber-800">
                  Fillers stripped: {telemetry.fillersRemoved.join(", ")}
                </span>
              )}
            </div>
            <span className="font-semibold text-emerald-700">
              {telemetry.estimatedTimeSaved}
            </span>
          </div>

          <div className="mt-2.5 flex flex-wrap gap-1.5">
            {telemetry.extractedEntities.map((ent, idx) => {
              const badgeColor =
                ent.kind === "party"
                  ? "bg-blue-50 text-blue-800 border-blue-200"
                  : ent.kind === "item"
                  ? "bg-orange-50 text-orange-800 border-orange-200"
                  : ent.kind === "amount"
                  ? "bg-emerald-50 text-emerald-800 border-emerald-200"
                  : ent.kind === "challan"
                  ? "bg-purple-50 text-purple-800 border-purple-200"
                  : "bg-slate-100 text-slate-800 border-slate-200";
              return (
                <span
                  key={idx}
                  className={`inline-flex items-center gap-1 rounded-lg border px-2 py-0.5 text-xs ${badgeColor}`}
                >
                  <span className="font-semibold opacity-75">{ent.label}:</span>
                  <span className="font-bold">{ent.value}</span>
                </span>
              );
            })}
          </div>
        </div>
      )}
    </section>
  );
}
