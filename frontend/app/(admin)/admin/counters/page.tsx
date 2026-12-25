import type { Metadata } from "next";

import { Counters } from "@/src/features/admin/counters";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Loket" };

export default function Page() {
  return (
    <Allowed anyOf={["counters.manage"]}>
      <Counters />
    </Allowed>
  );
}
