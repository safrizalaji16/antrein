import type { Metadata } from "next";

import { DisplayBoard } from "@/src/features/display/display-board";

export const metadata: Metadata = { title: "Layar antrean", robots: { index: false } };

export default async function PublicDisplayPage({ params }: Readonly<{ params: Promise<{ locationCode: string }> }>) {
  return <DisplayBoard code={(await params).locationCode} />;
}
