"use client";

import { useEffect, useState } from "react";

import { ButtonLink } from "@/src/components/button";
import { Notice } from "@/src/components/notice";
import { parseChallenge, saveChallenge } from "@/src/lib/challenge";

/** Where the location QR leads when it is scanned outside a ticket page. */
export function CheckInLanding() {
  const [state, setState] = useState<"reading" | "ready" | "missing">("reading");
  useEffect(() => {
    const timer = setTimeout(() => {
      const challenge = parseChallenge(window.location.hash);
      if (challenge) {
        saveChallenge(challenge);
        window.history.replaceState(null, "", window.location.pathname);
      }
      setState(challenge ? "ready" : "missing");
    }, 0);
    return () => clearTimeout(timer);
  }, []);
  return (
    <div className="grid max-w-xl gap-5">
      <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Check-in di lokasi</h1>
      {state === "reading" && <p role="status">Membaca kode QR</p>}
      {state === "ready" && (
        <>
          <Notice live tone="success">
            <p className="font-bold">QR lokasi sudah terbaca.</p>
          </Notice>
          <p className="text-lg">Buka tiket Anda di browser yang sama, lalu tekan Check-in sekarang. Kode ini berlaku paling lama 5 menit.</p>
        </>
      )}
      {state === "missing" && (
        <Notice tone="warning">
          <p className="font-bold">Pindai QR yang ditampilkan petugas di lokasi untuk check-in.</p>
        </Notice>
      )}
      <section aria-labelledby="belum-punya" className="grid gap-3 border-t-2 border-ink pt-5">
        <h2 className="text-xl font-bold" id="belum-punya">
          Belum punya tiket?
        </h2>
        <p>Ambil nomor sekarang lewat ponsel, atau minta petugas mendaftarkan Anda di tempat.</p>
        <ButtonLink className="justify-self-start" href="/" look="secondary">
          Ambil nomor antrean
        </ButtonLink>
      </section>
    </div>
  );
}
