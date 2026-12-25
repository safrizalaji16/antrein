"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { Skeleton } from "@/src/components/states";
import { useSession } from "@/src/lib/auth/session";

import { homeFor } from "./navigation";

/** Sends each role to the page where its work starts. */
export function StaffHome() {
  const router = useRouter();
  const { session } = useSession();
  useEffect(() => router.replace(homeFor(session.permissions)), [router, session.permissions]);
  return <Skeleton label="Membuka portal" />;
}
