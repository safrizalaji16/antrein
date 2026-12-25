import type { Metadata } from "next";

import { Allowed } from "@/src/features/staff/internal-shell";
import { QueueList } from "@/src/features/staff/queue-list";

export const metadata: Metadata = { title: "Daftar antrean" };

export default function Page() {
  return (
    <Allowed anyOf={["queues.read"]}>
      <QueueList />
    </Allowed>
  );
}
