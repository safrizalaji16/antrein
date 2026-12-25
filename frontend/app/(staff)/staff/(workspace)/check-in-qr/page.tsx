import type { Metadata } from "next";

import { Allowed } from "@/src/features/staff/internal-shell";
import { CheckInQr } from "@/src/features/staff/check-in-qr";

export const metadata: Metadata = { title: "QR check-in" };

export default function Page() {
  return (
    <Allowed anyOf={["queues.check_in"]}>
      <CheckInQr />
    </Allowed>
  );
}
