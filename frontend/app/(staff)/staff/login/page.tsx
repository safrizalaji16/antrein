import type { Metadata } from "next";

import { Wordmark } from "@/src/components/wordmark";
import { LoginForm } from "@/src/features/staff/login-form";
import { safeReturnPath } from "@/src/lib/auth/return-path";

export const metadata: Metadata = { title: "Masuk petugas", robots: { index: false } };

export default async function StaffLoginPage({ searchParams }: Readonly<{ searchParams: Promise<{ next?: string | string[] }> }>) {
  const { next } = await searchParams;
  return (
    <main className="mx-auto grid w-full max-w-md content-start gap-8 px-4 pt-3 pb-14 sm:pt-[12vh]" id="konten">
      <Wordmark />
      <div className="slip">
        <div className="grid gap-6 px-6 pt-7 pb-9">
          <h1 className="text-3xl font-extrabold tracking-tight">Portal petugas</h1>
          <LoginForm next={safeReturnPath(typeof next === "string" ? next : null)} />
        </div>
      </div>
    </main>
  );
}
