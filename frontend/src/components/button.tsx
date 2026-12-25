import Link from "next/link";
import type { ButtonHTMLAttributes, ReactNode } from "react";

import { cx } from "@/src/lib/cx";
import { Icon, type IconName } from "./icons";

type Look = "primary" | "secondary" | "quiet" | "danger" | "call";
type Size = "small" | "normal" | "large";

const base =
  "inline-flex items-center justify-center gap-2 rounded-control text-center font-bold no-underline transition-colors disabled:cursor-not-allowed disabled:opacity-55 aria-disabled:cursor-not-allowed aria-disabled:opacity-55";

const looks: Record<Look, string> = {
  primary: "bg-ink text-white enabled:hover:bg-ink-lift [a&]:hover:bg-ink-lift",
  secondary: "border-2 border-ink bg-paper text-ink enabled:hover:bg-desk [a&]:hover:bg-desk",
  quiet: "text-ink underline decoration-2 underline-offset-4 enabled:hover:bg-ink/8 [a&]:hover:bg-ink/8",
  danger: "bg-alert text-white enabled:hover:bg-alert-lift",
  call: "bg-marigold text-ink enabled:hover:brightness-95",
};

const sizes: Record<Size, string> = {
  small: "min-h-10 px-3 py-1.5 text-base",
  normal: "min-h-12 px-5 py-2.5",
  large: "min-h-16 px-6 py-3 text-xl",
};

export function buttonClass(look: Look = "primary", size: Size = "normal", extra?: string) {
  return cx(base, looks[look], sizes[size], extra);
}

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  look?: Look;
  size?: Size;
  icon?: IconName;
  /** Shown while the action is running; the button ignores further presses. */
  pendingLabel?: string;
  pending?: boolean;
};

export function Button({ look, size, icon, pending = false, pendingLabel, className, children, disabled, type = "button", ...rest }: Readonly<ButtonProps>) {
  return (
    <button {...rest} aria-busy={pending || undefined} className={buttonClass(look, size, className)} disabled={disabled || pending} type={type}>
      {icon && <Icon name={icon} />}
      {pending ? (pendingLabel ?? children) : children}
    </button>
  );
}

export function ButtonLink({ href, look, size, icon, className, children }: Readonly<{ href: string; look?: Look; size?: Size; icon?: IconName; className?: string; children: ReactNode }>) {
  return (
    <Link className={buttonClass(look, size, className)} href={href}>
      {icon && <Icon name={icon} />}
      {children}
    </Link>
  );
}

export const linkClass = "font-bold underline decoration-2 underline-offset-4 hover:decoration-4";
