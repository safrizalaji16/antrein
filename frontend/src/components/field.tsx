import type { ComponentPropsWithRef, ReactNode } from "react";
import { useId } from "react";

import { cx } from "@/src/lib/cx";

const control =
  "w-full min-h-12 rounded-control border-2 border-edge bg-paper px-3 py-2 text-ink aria-invalid:border-alert disabled:bg-desk disabled:text-ink-soft";

type Shell = { label: string; help?: ReactNode; error?: string; optional?: boolean; className?: string };

function describedBy(id: string, help: ReactNode, error?: string) {
  return cx(Boolean(help) && `${id}-help`, Boolean(error) && `${id}-error`) || undefined;
}

function FieldShell({ id, label, help, error, optional, className, children }: Readonly<Shell & { id: string; children: ReactNode }>) {
  return (
    <div className={cx("grid content-start gap-1.5", className)}>
      <label className="font-bold" htmlFor={id}>
        {label}
        {optional && <span className="font-normal text-ink-soft"> (opsional)</span>}
      </label>
      {help && (
        <p className="text-base text-ink-soft" id={`${id}-help`}>
          {help}
        </p>
      )}
      {children}
      <FieldError id={id} error={error} />
    </div>
  );
}

export function FieldError({ id, error }: Readonly<{ id: string; error?: string }>) {
  if (!error) return null;
  return (
    <p className="font-bold text-alert" id={`${id}-error`}>
      {error}
    </p>
  );
}

export function TextField({ label, help, error, optional, className, ...input }: Readonly<Shell & ComponentPropsWithRef<"input">>) {
  const generated = useId();
  const id = input.id ?? generated;
  return (
    <FieldShell className={className} error={error} help={help} id={id} label={label} optional={optional}>
      <input {...input} aria-describedby={describedBy(id, help, error)} aria-invalid={error ? true : undefined} className={control} id={id} />
    </FieldShell>
  );
}

export function TextArea({ label, help, error, optional, className, ...input }: Readonly<Shell & ComponentPropsWithRef<"textarea">>) {
  const generated = useId();
  const id = input.id ?? generated;
  return (
    <FieldShell className={className} error={error} help={help} id={id} label={label} optional={optional}>
      <textarea rows={3} {...input} aria-describedby={describedBy(id, help, error)} aria-invalid={error ? true : undefined} className={control} id={id} />
    </FieldShell>
  );
}

export function SelectField({ label, help, error, optional, className, children, ...input }: Readonly<Shell & ComponentPropsWithRef<"select">>) {
  const generated = useId();
  const id = input.id ?? generated;
  return (
    <FieldShell className={className} error={error} help={help} id={id} label={label} optional={optional}>
      <select {...input} aria-describedby={describedBy(id, help, error)} aria-invalid={error ? true : undefined} className={control} id={id}>
        {children}
      </select>
    </FieldShell>
  );
}

export function Checkbox({ children, error, help, className, ...input }: Readonly<ComponentPropsWithRef<"input"> & { error?: string; help?: ReactNode }>) {
  const generated = useId();
  const id = input.id ?? generated;
  return (
    <div className={cx("grid gap-1.5", className)}>
      <label className="flex min-h-11 items-start gap-3 py-1.5" htmlFor={id}>
        <input {...input} aria-describedby={describedBy(id, help, error)} aria-invalid={error ? true : undefined} className="mt-0.5 size-6 shrink-0 accent-ink" id={id} type="checkbox" />
        <span className="min-w-0">{children}</span>
      </label>
      {help && (
        <p className="text-base text-ink-soft" id={`${id}-help`}>
          {help}
        </p>
      )}
      <FieldError error={error} id={id} />
    </div>
  );
}

/** Moves focus to the first field the server or the browser rejected. */
export function focusFirstInvalid(form: HTMLFormElement | null) {
  requestAnimationFrame(() => form?.querySelector<HTMLElement>("[aria-invalid='true']")?.focus());
}
