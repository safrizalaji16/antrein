import type { Metadata } from "next";

import { BookingForm } from "@/src/features/booking/booking-form";
import { catalogPath, requestEarly } from "@/src/lib/api/early";

export const metadata: Metadata = { title: "Isi data kunjungan" };

type Query = Promise<Record<string, string | string[] | undefined>>;

function single(value: string | string[] | undefined) {
  return typeof value === "string" ? value : "";
}

export default async function BookPage({ searchParams }: Readonly<{ searchParams: Query }>) {
  const query = await searchParams;
  const code = single(query.location);
  if (code) requestEarly(catalogPath(code));
  return <BookingForm code={code} serviceId={single(query.service)} />;
}
