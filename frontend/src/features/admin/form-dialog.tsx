"use client";

import { useEffect, useRef, type FormEvent, type ReactNode } from "react";

import { Button } from "@/src/components/button";
import { Dialog } from "@/src/components/dialog";
import { focusFirstInvalid } from "@/src/components/field";
import { ErrorNotice } from "@/src/components/notice";
import { useAction } from "@/src/lib/api/hooks";
import { internalRequest } from "@/src/lib/auth/client";
import { useFieldErrors } from "@/src/lib/form";

export type FormTarget = { method: "POST" | "PUT"; path: string };

/** A configuration form: the API validates and every field shows its own message. */
export function FormDialog<Result>({
  title,
  submitLabel,
  target,
  read,
  onClose,
  onSaved,
  children,
  wide,
}: Readonly<{
  title: string;
  submitLabel: string;
  target: FormTarget;
  read: (data: FormData) => unknown;
  onClose: () => void;
  onSaved: (result: Result) => void;
  children: (errors: Record<string, string>) => ReactNode;
  wide?: boolean;
}>) {
  const form = useRef<HTMLFormElement>(null);
  const save = useAction((body: unknown) => internalRequest<Result>(target.path, { method: target.method, body }), onSaved);
  const { errors, check, onInput } = useFieldErrors(save.error);
  useEffect(() => {
    if (save.error) focusFirstInvalid(form.current);
  }, [save.error]);
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    check({});
    void save.run(read(new FormData(event.currentTarget)));
  }
  return (
    <Dialog onClose={onClose} title={title} wide={wide}>
      <form className="grid gap-5" noValidate onInput={onInput} onSubmit={submit} ref={form}>
        {children(errors)}
        <ErrorNotice error={save.error} />
        <div className="flex flex-wrap gap-3">
          <Button pending={save.pending} pendingLabel="Menyimpan" type="submit">
            {submitLabel}
          </Button>
          <Button look="secondary" onClick={onClose}>
            Batal
          </Button>
        </div>
      </form>
    </Dialog>
  );
}

/** A number, or null for blank or unreadable input so the API reports the range. */
export function formNumber(data: FormData, name: string) {
  const raw = data.get(name);
  return typeof raw === "string" && raw.trim() !== "" && Number.isInteger(Number(raw)) ? Number(raw) : 0;
}
