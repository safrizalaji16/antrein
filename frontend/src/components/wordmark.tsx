import Link from "next/link";

export function Wordmark({ href = "/", light = false }: Readonly<{ href?: string; light?: boolean }>) {
  return (
    <Link className={`inline-flex min-h-11 w-fit items-center gap-2.5 text-xl font-extrabold no-underline ${light ? "text-white" : "text-ink"}`} href={href}>
      <svg aria-hidden="true" className="size-8" viewBox="0 0 64 64">
        <path className={light ? "fill-white" : "fill-ink"} d="M10 6h44a4 4 0 0 1 4 4v42a5 5 0 0 0-8.7 3.3 5 5 0 0 0-8.6 0 5 5 0 0 0-8.7 0 5 5 0 0 0-8.7 0 5 5 0 0 0-8.6 0A5 5 0 0 0 6 52V10a4 4 0 0 1 4-4Z" />
        <path className={light ? "fill-ink" : "fill-marigold"} d="M22.4 43 29.6 17h5.1l7.2 26h-5.6l-1.4-5.6h-5.6L27.9 43Zm8-10.1h3.4l-1.7-7Z" />
      </svg>
      Antrein
    </Link>
  );
}
