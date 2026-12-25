import type { Metadata } from "next";

import { Allowed } from "@/src/features/staff/internal-shell";
import { WalkIn } from "@/src/features/staff/walk-in";

export const metadata: Metadata = { title: "Daftarkan di tempat" };

export default function Page() {
  return (
    <Allowed anyOf={["queues.create_walkin"]}>
      <WalkIn />
    </Allowed>
  );
}
