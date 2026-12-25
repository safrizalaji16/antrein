import type { Metadata } from "next";

import { LiveOperations } from "./live-operations";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Pantauan" };

export default function Page() {
  return (
    <Allowed anyOf={["operations.read"]}>
      <LiveOperations />
    </Allowed>
  );
}
