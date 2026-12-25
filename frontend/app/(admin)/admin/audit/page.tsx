import type { Metadata } from "next";

import { AuditLog } from "@/src/features/admin/audit-log";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Catatan audit" };

export default function Page() {
  return (
    <Allowed anyOf={["audit_logs.read"]}>
      <AuditLog />
    </Allowed>
  );
}
