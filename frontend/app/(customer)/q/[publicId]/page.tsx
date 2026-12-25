import type { Metadata } from "next";

import { TicketView } from "@/src/features/ticket/ticket-view";

export const metadata: Metadata = { title: "Tiket antrean", robots: { index: false, follow: false } };

export default async function TicketPage({ params }: Readonly<{ params: Promise<{ publicId: string }> }>) {
  return <TicketView publicId={(await params).publicId} />;
}
