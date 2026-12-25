import type { Metadata } from "next";

import { TicketCheckIn } from "@/src/features/check-in/ticket-check-in";

export const metadata: Metadata = { title: "Check-in", robots: { index: false, follow: false } };

export default async function TicketCheckInPage({ params }: Readonly<{ params: Promise<{ publicId: string }> }>) {
  return <TicketCheckIn publicId={(await params).publicId} />;
}
