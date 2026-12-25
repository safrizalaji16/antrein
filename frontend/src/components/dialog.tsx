"use client";

import { useEffect, useId, useRef, type ReactNode } from "react";

import { cx } from "@/src/lib/cx";
import { Icon } from "./icons";

/** Native modal dialog: the browser traps focus, handles Escape and restores focus. */
export function Dialog({ title, onClose, children, wide = false }: Readonly<{ title: string; onClose: () => void; children: ReactNode; wide?: boolean }>) {
  const ref = useRef<HTMLDialogElement>(null);
  const heading = useId();
  useEffect(() => {
    const dialog = ref.current;
    if (dialog && !dialog.open) dialog.showModal();
    return () => dialog?.close();
  }, []);
  return (
    <dialog
      aria-labelledby={heading}
      className={cx("m-auto max-h-[92dvh] w-[calc(100%-1.5rem)] overflow-y-auto rounded-sheet bg-paper p-0 text-ink", wide ? "max-w-3xl" : "max-w-lg")}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
      ref={ref}
    >
      <div className="sticky top-0 z-10 flex items-start justify-between gap-4 border-b border-rule bg-paper px-5 py-3">
        <h2 className="py-1.5 text-xl font-bold" id={heading}>
          {title}
        </h2>
        <button aria-label="Tutup" className="grid size-11 shrink-0 place-items-center rounded-control hover:bg-desk" onClick={onClose} type="button">
          <Icon name="cross" />
        </button>
      </div>
      <div className="grid gap-5 px-5 py-5">{children}</div>
    </dialog>
  );
}
