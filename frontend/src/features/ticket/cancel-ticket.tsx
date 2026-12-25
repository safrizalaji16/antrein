"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { ErrorNotice } from "@/src/components/notice";
import { publicRequest } from "@/src/lib/api/client";
import { useAction } from "@/src/lib/api/hooks";
import type { Ticket } from "@/src/lib/api/types";

export function CancelTicket({ publicId, number, onCancelled }: Readonly<{ publicId: string; number: string; onCancelled: (ticket: Ticket) => void }>) {
  const [open, setOpen] = useState(false);
  const cancel = useAction(
    (_: null, key) => publicRequest<Ticket>(`/api/v1/queues/${encodeURIComponent(publicId)}/cancel`, { method: "POST", body: { confirm: true }, idempotencyKey: key }),
    (ticket) => {
      setOpen(false);
      onCancelled(ticket);
    },
  );
  return (
    <>
      <Button className="-ml-5 justify-self-start" look="quiet" onClick={() => setOpen(true)}>
        Batalkan tiket
      </Button>
      {open && (
        <Dialog onClose={() => setOpen(false)} title={`Batalkan tiket ${number}?`}>
          <p>Nomor Anda dilepas dan tidak dapat dikembalikan. Untuk dilayani, Anda perlu mengambil nomor baru.</p>
          <ErrorNotice error={cancel.error} />
          <div className="flex flex-col gap-3 sm:flex-row">
            <Button look="danger" onClick={() => void cancel.run(null)} pending={cancel.pending} pendingLabel="Membatalkan">
              Batalkan tiket
            </Button>
            <Button look="secondary" onClick={() => setOpen(false)}>
              Simpan tiket saya
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}
