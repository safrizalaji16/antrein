import type { Metadata } from "next";

import { Schedules } from "@/src/features/admin/schedules";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Jadwal" };

export default function Page() {
  return (
    <Allowed anyOf={["schedules.manage", "schedules.override"]}>
      <Schedules />
    </Allowed>
  );
}
