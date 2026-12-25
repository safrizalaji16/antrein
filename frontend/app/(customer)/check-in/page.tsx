import type { Metadata } from "next";

import { CheckInLanding } from "@/src/features/check-in/landing";

export const metadata: Metadata = { title: "Check-in di lokasi" };

export default function CheckInPage() {
  return <CheckInLanding />;
}
