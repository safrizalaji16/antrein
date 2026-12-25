import type { Metadata } from "next";

import { ServiceList } from "@/src/features/booking/service-list";
import { catalogPath, requestEarly } from "@/src/lib/api/early";

export const metadata: Metadata = { title: "Pilih layanan" };

export default async function ServicesPage({ params }: Readonly<{ params: Promise<{ code: string }> }>) {
  const { code } = await params;
  requestEarly(catalogPath(code));
  return <ServiceList code={code} />;
}
