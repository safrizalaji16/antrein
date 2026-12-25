"use client";

import { useRef, useState, type FormEvent } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { focusFirstInvalid, TextField } from "@/src/components/field";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { useAction } from "@/src/lib/api/hooks";
import { announceSession, internalRequest } from "@/src/lib/auth/client";
import { useFieldErrors } from "@/src/lib/form";

export function ChangePassword({ onClose }: Readonly<{ onClose: () => void }>) {
  const form = useRef<HTMLFormElement>(null);
  const [done, setDone] = useState(false);
  const change = useAction(
    (body: { currentPassword: string; newPassword: string }) => internalRequest("/api/v1/auth/password", { method: "POST", body }),
    () => setDone(true),
  );
  const { errors, check, onInput } = useFieldErrors(change.error);
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const read = (name: string) => data.get(name) as string;
    const problems: Record<string, string> = {};
    if (!read("currentPassword")) problems.currentPassword = "Isi kata sandi saat ini.";
    if (read("newPassword").length < 12) problems.newPassword = "Gunakan minimal 12 karakter.";
    else if (read("newPassword") !== read("repeat")) problems.repeat = "Kedua kata sandi baru belum sama.";
    if (!check(problems)) {
      focusFirstInvalid(form.current);
      return;
    }
    void change.run({ currentPassword: read("currentPassword"), newPassword: read("newPassword") });
  }
  return (
    <Dialog onClose={done ? () => announceSession("ended") : onClose} title="Ganti kata sandi">
      {done ? (
        <>
          <Notice live tone="success">
            <p className="font-bold">Kata sandi sudah diganti. Semua sesi ditutup, jadi masuk lagi dengan kata sandi baru.</p>
          </Notice>
          <Button className="justify-self-start" onClick={() => announceSession("ended")}>
            Masuk lagi
          </Button>
        </>
      ) : (
        <form className="grid gap-5" noValidate onInput={onInput} onSubmit={submit} ref={form}>
          <TextField autoComplete="current-password" error={errors.currentPassword} label="Kata sandi saat ini" name="currentPassword" type="password" />
          <TextField autoComplete="new-password" error={errors.newPassword} help="Minimal 12 karakter." label="Kata sandi baru" maxLength={128} name="newPassword" type="password" />
          <TextField autoComplete="new-password" error={errors.repeat} label="Ulangi kata sandi baru" maxLength={128} name="repeat" type="password" />
          <ErrorNotice error={change.error} />
          <Button className="justify-self-start" pending={change.pending} pendingLabel="Menyimpan" type="submit">
            Ganti kata sandi
          </Button>
        </form>
      )}
    </Dialog>
  );
}
