import type { StaffTicket } from "@/src/lib/api/types";
import { formatTime } from "@/src/lib/format";
import { sourceLabel } from "@/src/lib/labels";

function answer(value: string | number | boolean) {
  if (typeof value === "boolean") return value ? "Ya" : "Tidak";
  return String(value);
}

/** `topikKonsultasi` reads as `Topik konsultasi`. */
function fieldName(key: string) {
  const words = key.replace(/([A-Z])/g, " $1").toLowerCase();
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** What an officer may see about a customer: an alias and a masked phone number. */
export function TicketFacts({ ticket, timezone }: Readonly<{ ticket: StaffTicket; timezone: string }>) {
  const facts: [string, string][] = [
    ["Pelanggan", ticket.customerAlias],
    ["Telepon", ticket.maskedPhone],
    ["Layanan", ticket.serviceName],
    ["Pendaftaran", `${sourceLabel[ticket.source]}, ${formatTime(ticket.bookedAt, timezone)}`],
    ["Kode tiket", ticket.bookingCode],
    ...Object.entries(ticket.fields).map(([key, value]): [string, string] => [fieldName(key), answer(value)]),
  ];
  if (ticket.checkedInAt) facts.splice(4, 0, ["Check-in", formatTime(ticket.checkedInAt, timezone)]);
  return (
    <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-5 gap-y-1.5">
      {facts.map(([label, value]) => (
        <div className="contents" key={label}>
          <dt>{label}</dt>
          <dd className="font-bold break-words">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
