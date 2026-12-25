import type { Metadata } from "next";

import { Users } from "@/src/features/admin/users";
import { Allowed } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { title: "Pengguna" };

export default function Page() {
  return (
    <Allowed anyOf={["users.manage"]}>
      <Users />
    </Allowed>
  );
}
