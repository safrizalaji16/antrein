"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { focusFirstInvalid, TextField } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { exchange } from "@/src/lib/api/client";
import { useAction } from "@/src/lib/api/hooks";
import type { Session } from "@/src/lib/api/types";
import { announceSession, csrfToken } from "@/src/lib/auth/client";
import { formText, useFieldErrors } from "@/src/lib/form";

export function LoginForm({ next }: Readonly<{ next: string }>) {
  const router = useRouter();
  const form = useRef<HTMLFormElement>(null);
  const login = useAction(
    async (input: { login: string; password: string }) => {
      const headers = { "X-CSRF-Token": await csrfToken() };
      return (await exchange<{ data: Session }>("/api/v1/auth/login", { method: "POST", body: input, headers })).body.data;
    },
    () => {
      announceSession("started");
      router.replace(next);
    },
  );
  const { errors, check, onInput } = useFieldErrors(login.error);
  useEffect(() => {
    if (login.error) form.current?.querySelector<HTMLInputElement>("input[name='password']")?.select();
  }, [login.error]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const password = data.get("password");
    const problems: Record<string, string> = {};
    if (!formText(data, "login")) problems.login = "Isi nama pengguna.";
    if (typeof password !== "string" || !password) problems.password = "Isi kata sandi.";
    if (!check(problems)) {
      focusFirstInvalid(form.current);
      return;
    }
    void login.run({ login: formText(data, "login"), password: password as string });
  }

  return (
    <form className="grid gap-5" noValidate onInput={onInput} onSubmit={submit} ref={form}>
      <TextField autoCapitalize="none" autoComplete="username" error={errors.login} label="Nama pengguna" maxLength={64} name="login" required spellCheck={false} />
      <TextField autoComplete="current-password" error={errors.password} label="Kata sandi" maxLength={128} name="password" required type="password" />
      <ErrorNotice error={login.error} />
      <Button pending={login.pending} pendingLabel="Memeriksa" size="large" type="submit">
        Masuk
      </Button>
      <p className="text-ink-soft">Lupa kata sandi? Minta Administrator mengatur ulang akun Anda.</p>
    </form>
  );
}
