"use client";

import { useState } from "react";

import { OperationsView } from "@/src/features/admin/operations";
import { TicketDetail } from "@/src/features/staff/ticket-detail";
import type { StaffTicket } from "@/src/lib/api/types";
import { useSession } from "@/src/lib/auth/session";

/** Route composition: the monitoring board opens the shared ticket detail. */
export function LiveOperations() {
  const { location } = useSession();
  const [ticket, setTicket] = useState<StaffTicket | null>(null);
  if (!location) return null;
  return (
    <>
      <OperationsView key={location.id} location={location} onOpenTicket={setTicket} />
      {ticket && <TicketDetail id={ticket.id} onChanged={() => undefined} onClose={() => setTicket(null)} timezone={location.timezone} />}
    </>
  );
}
