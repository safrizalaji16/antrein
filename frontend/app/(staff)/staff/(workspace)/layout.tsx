import type { Metadata } from "next";
import type { ReactNode } from "react";

import { InternalShell } from "@/src/features/staff/internal-shell";

export const metadata: Metadata = { robots: { index: false, follow: false } };

export default function WorkspaceLayout({ children }: Readonly<{ children: ReactNode }>) {
  return <InternalShell>{children}</InternalShell>;
}
