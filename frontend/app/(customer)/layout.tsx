import type { ReactNode } from "react";

import { AppShell } from "@/src/components/app-shell";

export default function CustomerLayout({ children }: Readonly<{ children: ReactNode }>) {
  return <AppShell>{children}</AppShell>;
}
