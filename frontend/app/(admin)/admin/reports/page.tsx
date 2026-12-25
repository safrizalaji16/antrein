import type { Metadata } from "next";

import { Reports } from "@/src/features/admin/reports";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Laporan" };

export default function Page() {
  return (
    <Allowed anyOf={["reports.read", "reports.read_own"]}>
      <Reports />
    </Allowed>
  );
}
