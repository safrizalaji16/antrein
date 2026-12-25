import type { ReactNode } from "react";

const shapes = {
  clock: <path d="M12 7v5l3.5 2M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />,
  check: <path d="m5 12.5 4.5 4.5L19 7.5" />,
  bell: <path d="M6 16V10.5a6 6 0 0 1 12 0V16l1.5 2h-15L6 16Zm4 4.5h4" />,
  counter: <path d="M4 20V10h16v10M4 14h16M8.5 6.5a3.5 3.5 0 0 1 7 0V10h-7V6.5Z" />,
  pause: <path d="M9 6v12M15 6v12" />,
  cross: <path d="m6.5 6.5 11 11m0-11-11 11" />,
  minus: <path d="M6 12h12" />,
  slip: <path d="M6 3.5h12v16l-2-1.5-2 1.5-2-1.5-2 1.5-2-1.5-2 1.5v-16ZM9 8h6M9 12h6" />,
  pin: <path d="M12 21s7-6.2 7-11.2a7 7 0 1 0-14 0C5 14.8 12 21 12 21Zm0-8.7a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z" />,
  warning: <path d="M12 4 2.8 19.5h18.4L12 4Zm0 6v4.5m0 2.5v.1" />,
  info: <path d="M12 11v5.5m0-9v.1M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />,
  offline: <path d="M3 3.5 20.5 21M8.5 15.5a5 5 0 0 1 5.3-1.1M5 12a10 10 0 0 1 4.5-2.5m5.5.3A10 10 0 0 1 19 12M2 8.5a14.5 14.5 0 0 1 4.5-2.8M10.5 4.7A14.5 14.5 0 0 1 22 8.5M12 19.5v.1" />,
  camera: <path d="M4 8h3.5L9 5.5h6L16.5 8H20v11H4V8Zm8 8.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Z" />,
  copy: <path d="M9 9h10.5v11.5H9V9Zm-3.5 6H4.5V3.5H15V5" />,
  sound: <path d="M4 9.5v5h3.5L12 18.5v-13L7.5 9.5H4Zm12-.5a4.5 4.5 0 0 1 0 6m2.5-8.5a8 8 0 0 1 0 11" />,
  mute: <path d="M4 9.5v5h3.5L12 18.5v-13L7.5 9.5H4Zm12.5 0 5 5m0-5-5 5" />,
  menu: <path d="M4 7h16M4 12h16M4 17h16" />,
  search: <path d="m15.5 15.5 5 5M17.5 10.5a7 7 0 1 1-14 0 7 7 0 0 1 14 0Z" />,
  plus: <path d="M12 5v14M5 12h14" />,
  back: <path d="M14.5 5.5 8 12l6.5 6.5" />,
  refresh: <path d="M19.5 12a7.5 7.5 0 1 1-2.2-5.3L19.5 9m0-5v5h-5" />,
  user: <path d="M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Zm-7.5 8.5a7.5 7.5 0 0 1 15 0" />,
  download: <path d="M12 4v11m-4.5-4L12 15.5l4.5-4.5M4.5 19.5h15" />,
  screen: <path d="M3.5 5h17v11.5h-17V5ZM8.5 20h7M12 16.5V20" />,
} satisfies Record<string, ReactNode>;

export type IconName = keyof typeof shapes;

/** Decorative by default: the text next to it carries the meaning. */
export function Icon({ name, className = "size-5" }: Readonly<{ name: IconName; className?: string }>) {
  return (
    <svg aria-hidden="true" className={`shrink-0 ${className}`} fill="none" stroke="currentColor" strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" viewBox="0 0 24 24">
      {shapes[name]}
    </svg>
  );
}
