"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { QrCode } from "@/src/components/qr-code";

/** Hands a ticket link to the customer in person; it is shown once and never stored. */
export function TicketLink({ publicId, number }: Readonly<{ publicId: string; number: string }>) {
  const [message, setMessage] = useState("");
  const url = `${window.location.origin}/q/${publicId}`;
  return (
    <div className="grid gap-3">
      <p>Minta pelanggan memindai kode ini dengan kamera ponselnya untuk membuka tiket {number}. Tautan ini tidak akan ditampilkan lagi.</p>
      <QrCode className="w-56 rounded-control border-2 border-ink" label={`Kode QR tautan tiket ${number}`} value={url} />
      <Button
        className="justify-self-start"
        icon="copy"
        look="secondary"
        onClick={() => {
          navigator.clipboard.writeText(url).then(
            () => setMessage("Tautan disalin."),
            () => setMessage("Tautan tidak dapat disalin di browser ini."),
          );
        }}
        size="small"
      >
        Salin tautan
      </Button>
      <p role="status">{message}</p>
    </div>
  );
}
