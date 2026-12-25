import type { Metadata } from "next";

import { Services } from "@/src/features/admin/services";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Layanan" };

export default function Page() {
  return (
    <Allowed anyOf={["services.manage"]}>
      <Services />
    </Allowed>
  );
}
