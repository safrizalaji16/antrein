"use client";

import { useEffect, useRef, useState } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { Checkbox, SelectField } from "@/src/components/field";
import { Icon } from "@/src/components/icons";
import { Notice } from "@/src/components/notice";
import { serverNow } from "@/src/lib/api/clock";
import type { DisplayCall } from "@/src/lib/api/types";

import { announcement, Announcer, browserSpeech, defaultVoice, isIndonesian, loadVoice, resetVoice, saveVoice, type VoiceSettings } from "./voice";

/** Voice for one display device: off until an operator turns it on here. */
export function VoicePanel({ calls }: Readonly<{ calls: DisplayCall[] }>) {
  const [settings, setSettings] = useState<VoiceSettings | null>(null);
  const [voices, setVoices] = useState<SpeechSynthesisVoice[]>([]);
  const [open, setOpen] = useState(false);
  const [supported, setSupported] = useState(true);
  const [blocked, setBlocked] = useState(false);
  const current = useRef(defaultVoice);
  const announcer = useRef<Announcer | null>(null);

  useEffect(() => {
    if (!("speechSynthesis" in window)) {
      const timer = setTimeout(() => {
        setSupported(false);
        setSettings(defaultVoice);
      }, 0);
      return () => clearTimeout(timer);
    }
    const speaker = new Announcer(browserSpeech(() => current.current, () => setBlocked(true)), serverNow);
    announcer.current = speaker;
    const read = () => setVoices(speechSynthesis.getVoices());
    const timer = setTimeout(() => {
      current.current = loadVoice();
      setSettings(current.current);
      read();
    }, 0);
    speechSynthesis.addEventListener("voiceschanged", read);
    return () => {
      clearTimeout(timer);
      speechSynthesis.removeEventListener("voiceschanged", read);
      speaker.stop();
      announcer.current = null;
    };
  }, []);

  useEffect(() => {
    if (settings) announcer.current?.observe(calls, !settings.enabled || settings.muted);
  }, [calls, settings]);

  if (!settings) return null;
  const change = (patch: Partial<VoiceSettings>) => {
    const next = { ...settings, ...patch };
    current.current = next;
    setSettings(next);
    saveVoice(next);
    if (!next.enabled || next.muted) announcer.current?.stop();
  };
  const indonesian = voices.filter(isIndonesian);
  const speaking = settings.enabled && !settings.muted;
  const control = "inline-flex min-h-11 items-center gap-2 rounded-control px-3 font-bold hover:bg-white/15 focus-visible:outline-white";

  return (
    <>
      {blocked && settings.enabled && (
        <button className="inline-flex min-h-11 items-center gap-2 rounded-control bg-marigold px-3 font-bold text-ink focus-visible:outline-white" onClick={() => setBlocked(false)} type="button">
          <Icon name="sound" />
          Tekan untuk mengaktifkan suara lagi
        </button>
      )}
      {settings.enabled && (
        <button aria-pressed={settings.muted} className={control} onClick={() => change({ muted: !settings.muted })} type="button">
          <Icon name={settings.muted ? "mute" : "sound"} />
          {settings.muted ? "Bunyikan" : "Bisukan"}
        </button>
      )}
      <button className={control} onClick={() => setOpen(true)} type="button">
        {!settings.enabled && <Icon name="mute" />}
        {settings.enabled ? "Atur suara" : "Suara mati"}
      </button>
      {open && (
        <Dialog onClose={() => setOpen(false)} title="Suara panggilan">
          {!supported && (
            <Notice tone="warning">
              <p className="font-bold">Browser ini tidak dapat membacakan panggilan. Layar tetap menampilkan nomor seperti biasa.</p>
            </Notice>
          )}
          {supported && (
            <>
              <p>Suara memakai pembaca bawaan perangkat ini. Pastikan pengeras suara yang benar sudah tersambung, lalu coba suaranya.</p>
              <Checkbox checked={settings.enabled} onChange={(event) => change({ enabled: event.target.checked, muted: false })}>
                Bacakan nomor yang dipanggil di perangkat ini
              </Checkbox>
              {indonesian.length === 0 && (
                <Notice live tone="warning">
                  <p className="font-bold">Suara bahasa Indonesia tidak ditemukan. Perangkat akan memakai suara bawaannya, jadi pelafalan bisa berbeda.</p>
                </Notice>
              )}
              {voices.length > 0 && (
                <SelectField label="Suara" onChange={(event) => change({ voiceURI: event.target.value || null })} value={settings.voiceURI ?? ""}>
                  <option value="">Otomatis</option>
                  {(indonesian.length > 0 ? indonesian : voices).map((voice) => (
                    <option key={voice.voiceURI} value={voice.voiceURI}>
                      {voice.name} ({voice.lang})
                    </option>
                  ))}
                </SelectField>
              )}
              <label className="grid gap-2 font-bold">
                Volume {Math.round(settings.volume * 100)}%
                <input className="h-11 w-full accent-ink" max={100} min={0} onChange={(event) => change({ volume: Number(event.target.value) / 100 })} step={5} type="range" value={Math.round(settings.volume * 100)} />
              </label>
              <div className="flex flex-wrap gap-3">
                <Button
                  icon="sound"
                  onClick={() => {
                    announcer.current?.stop();
                    browserSpeech(() => settings).speak(announcement({ number: "CS-023", counterNumber: 2 }), () => undefined);
                  }}
                >
                  Coba suara
                </Button>
                <Button look="secondary" onClick={() => announcer.current?.stop()}>
                  Hentikan
                </Button>
                <Button
                  look="quiet"
                  onClick={() => {
                    announcer.current?.stop();
                    resetVoice();
                    current.current = defaultVoice;
                    setSettings(defaultVoice);
                  }}
                >
                  Kembalikan setelan awal
                </Button>
              </div>
              <p className="text-ink-soft">{speaking ? "Suara aktif. Panggilan yang lebih lama dari 30 detik tidak dibacakan." : "Suara tidak aktif. Layar tetap menampilkan semua panggilan."}</p>
            </>
          )}
        </Dialog>
      )}
    </>
  );
}
