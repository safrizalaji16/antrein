"use client";

import { useState, type FormEvent } from "react";

import type { ApiError } from "@/src/lib/api/client";

/**
 * Field messages from the browser check and the API. A message disappears as
 * soon as its field is edited and all of them are judged again on submit.
 */
export function useFieldErrors(error: ApiError | null) {
  const [local, setLocal] = useState<Record<string, string>>({});
  const [edited, setEdited] = useState<string[]>([]);
  const errors = Object.fromEntries(Object.entries({ ...error?.fields, ...local }).filter(([name]) => !edited.includes(name)));

  function check(problems: Record<string, string>) {
    setLocal(problems);
    setEdited([]);
    return Object.keys(problems).length === 0;
  }
  function onInput(event: FormEvent<HTMLFormElement>) {
    const { name } = event.target as HTMLInputElement;
    if (name && errors[name]) setEdited((names) => [...names, name]);
  }
  return { errors, check, onInput };
}

/** Trimmed text of a submitted control. */
export function formText(data: FormData, name: string) {
  const value = data.get(name);
  return typeof value === "string" ? value.trim() : "";
}
