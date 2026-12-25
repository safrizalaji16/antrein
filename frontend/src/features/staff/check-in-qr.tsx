"use client";

import { useCallback, useEffect, useState } from "react";

import { Button } from "@/src/components/button";
import { ErrorNotice } from "@/src/components/notice";
import { QrCode } from "@/src/components/qr-code";
import { PageTitle, Skeleton } from "@/src/components/states";
import { asApiError, type ApiError } from "@/src/lib/api/client";
import { serverNow } from "@/src/lib/api/clock";
import { useNow } from "@/src/lib/api/hooks";
import type { CheckInChallenge, Location } from "@/src/lib/api/types";
import { internalRequest } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formatTimer } from "@/src/lib/format";

/** Replaced well before it expires, so a code on screen always has time left to scan. */
const MARGIN = 90_000;
const RETRY = 5_000;

function Rotating({ location }: Readonly<{ location: Location }>) {
  const [challenge, setChallenge] = useState<CheckInChallenge | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [attempt, setAttempt] = useState(0);
  const now = useNow();
  const renew = useCallback(() => setAttempt((value) => value + 1), []);

  useEffect(() => {
    let stopped = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    internalRequest<CheckInChallenge>(`/api/v1/staff/locations/${location.id}/check-in-challenge`).then(
      (fresh) => {
        if (stopped) return;
        setChallenge(fresh);
        setError(null);
        timer = setTimeout(renew, Math.max(Date.parse(fresh.expiresAt) - serverNow() - MARGIN, RETRY));
      },
      (cause: unknown) => {
        if (stopped) return;
        setError(asApiError(cause));
        timer = setTimeout(renew, RETRY);
      },
    );
    return () => {
      stopped = true;
      clearTimeout(timer);
    };
  }, [attempt, location.id, renew]);

  const left = challenge && now !== null ? Date.parse(challenge.expiresAt) - now : 0;
  const valid = challenge !== null && (now === null || left > 0);
  return (
    <div className="grid gap-5" id="qr-layar-penuh">
      {error && <ErrorNotice error={error} onRetry={renew} />}
      {valid && (
        <div className="slip w-full max-w-lg">
          <div className="grid justify-items-center gap-4 px-6 pt-7 pb-10 text-center">
            <p className="text-2xl font-extrabold">Pindai untuk check-in</p>
            <QrCode className="w-full max-w-sm" label={`Kode QR check-in ${location.name}`} value={`${window.location.origin}/check-in#${challenge.challenge}`} />
            <p className="text-lg">
              {location.name}
              <br />
              <span className="tabular-nums">Kode ini berlaku {formatTimer(left)} lagi dan berganti sendiri.</span>
            </p>
          </div>
        </div>
      )}
      {!valid && !error && <Skeleton label="Membuat kode QR" rows={4} />}
    </div>
  );
}

export function CheckInQr() {
  const { location } = useSession();
  if (!location) return null;
  return (
    <div className="grid gap-6">
      <PageTitle
        actions={
          <Button icon="screen" look="secondary" onClick={() => void document.getElementById("qr-layar-penuh")?.requestFullscreen?.()} size="small">
            Layar penuh
          </Button>
        }
        title="QR check-in"
      >
        <p>Tampilkan halaman ini di pintu masuk atau meja informasi. Pelanggan memindainya untuk membuktikan sudah tiba di {location.name}.</p>
      </PageTitle>
      <Rotating key={location.id} location={location} />
    </div>
  );
}
