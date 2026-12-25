"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { ErrorNotice } from "@/src/components/notice";

import { useAlertPreference } from "./alerts";

/** The link is the only way back to a guest ticket, so keeping it is a real step. */
export function KeepLink({ number }: Readonly<{ number: string }>) {
  const [message, setMessage] = useState("");
  async function keep() {
    const url = window.location.href;
    if (typeof navigator.share === "function") {
      try {
        await navigator.share({ title: `Tiket ${number}`, url });
        return;
      } catch (cause) {
        if (cause instanceof DOMException && cause.name === "AbortError") return;
      }
    }
    try {
      await navigator.clipboard.writeText(url);
      setMessage("Tautan tiket disalin.");
    } catch {
      setMessage("Tautan tidak dapat disalin. Salin alamat halaman ini dari bilah alamat browser.");
    }
  }
  return (
    <section aria-labelledby="simpan-tautan" className="grid gap-2">
      <h2 className="text-xl font-bold" id="simpan-tautan">
        Simpan tautan tiket
      </h2>
      <p>Tautan halaman ini adalah kunci tiket Anda. Simpan supaya bisa dibuka lagi, dan jangan bagikan kepada orang lain.</p>
      <Button className="mt-1 justify-self-start" icon="copy" look="secondary" onClick={() => void keep()}>
        Simpan tautan
      </Button>
      <p role="status">{message}</p>
    </section>
  );
}

export function AlertPreference({ publicId, enabled, onChanged }: Readonly<{ publicId: string; enabled: boolean; onChanged: () => void }>) {
  const preference = useAlertPreference(publicId, enabled, onChanged);
  if (preference.support === null) return null;
  return (
    <section aria-labelledby="pemberitahuan" className="grid gap-2">
      <h2 className="text-xl font-bold" id="pemberitahuan">
        Pemberitahuan di perangkat ini
      </h2>
      {preference.support === "unsupported" && <p>Browser ini tidak mendukung pemberitahuan. Biarkan halaman ini terbuka untuk melihat perubahan.</p>}
      {preference.support === "denied" && <p>Pemberitahuan diblokir di browser ini. Anda dapat mengizinkannya lagi lewat pengaturan situs. Halaman ini tetap berubah sendiri selama terbuka.</p>}
      {preference.support === "available" && (
        <>
          <p>
            {preference.enabled
              ? "Aktif. Browser memberi tahu saat giliran Anda dekat atau status berubah, selama halaman ini tetap terbuka di latar belakang."
              : "Dapatkan pemberitahuan saat giliran Anda dekat. Halaman ini harus tetap terbuka, walau Anda sedang memakai aplikasi lain."}
          </p>
          <Button className="mt-1 justify-self-start" icon="bell" look="secondary" onClick={() => void preference.change(!preference.enabled)} pending={preference.pending}>
            {preference.enabled ? "Matikan pemberitahuan" : "Aktifkan pemberitahuan"}
          </Button>
        </>
      )}
      <ErrorNotice error={preference.error} />
    </section>
  );
}
