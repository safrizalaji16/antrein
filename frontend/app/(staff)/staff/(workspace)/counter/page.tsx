import type { Metadata } from "next";

import { Allowed } from "@/src/features/staff/internal-shell";
import { CounterView } from "@/src/features/staff/counter-view";

export const metadata: Metadata = { title: "Loket saya" };

export default function Page() {
  return (
    <Allowed anyOf={["counters.operate"]}>
      <CounterView />
    </Allowed>
  );
}
