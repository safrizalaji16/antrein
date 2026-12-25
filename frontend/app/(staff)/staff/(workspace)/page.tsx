import type { Metadata } from "next";

import { StaffHome } from "@/src/features/staff/home";

export const metadata: Metadata = { title: "Portal petugas" };

export default function StaffHomePage() {
  return <StaffHome />;
}
