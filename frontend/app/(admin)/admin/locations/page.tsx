import type { Metadata } from "next";

import { Locations } from "@/src/features/admin/locations";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Lokasi" };

export default function Page() {
  return (
    <Allowed anyOf={["locations.manage"]}>
      <Locations />
    </Allowed>
  );
}
