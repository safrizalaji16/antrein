"use client";

import { Button } from "@/src/components/button";
import { Checkbox, FieldError, SelectField, TextArea, TextField } from "@/src/components/field";
import type { ServiceField } from "@/src/lib/api/types";

const LIMIT = 6;

/** A question while it is edited. Its key is fixed on first save; option lines stay as typed until then. */
export type DraftField = Omit<ServiceField, "options"> & { optionLines: string; id: number };

export function toDraft(fields: ServiceField[]): DraftField[] {
  return fields.map((field, id) => ({ ...field, optionLines: (field.options ?? []).join("\n"), id }));
}

/** `Topik konsultasi` becomes `topikKonsultasi`, the stable name stored with each answer. */
export function fieldKey(label: string) {
  const words = label
    .normalize("NFD")
    .replace(/[^A-Za-z0-9 ]/g, "")
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean);
  const key = words.map((word, index) => (index === 0 ? word : word.charAt(0).toUpperCase() + word.slice(1))).join("");
  return key.replace(/^[^a-z]+/, "").slice(0, 40);
}

export function fromDraft(fields: DraftField[]): ServiceField[] {
  return fields.map(({ key, label, type, required, min, max, purpose, optionLines }) => ({
    key: key || fieldKey(label),
    label: label.trim(),
    type,
    required,
    purpose: purpose.trim(),
    ...(type === "SELECT" && { options: optionLines.split("\n").map((line) => line.trim()).filter(Boolean) }),
    ...(type === "NUMBER" && { min: min ?? 0, max: max ?? 0 }),
  }));
}

/** Structured questions only: free text would collect data nobody approved. */
export function ServiceFieldsEditor({ fields, onChange, errors }: Readonly<{ fields: DraftField[]; onChange: (fields: DraftField[]) => void; errors: Record<string, string> }>) {
  const change = (id: number, patch: Partial<DraftField>) => onChange(fields.map((field) => (field.id === id ? { ...field, ...patch } : field)));
  return (
    <fieldset className="grid gap-4 border-t border-rule pt-4">
      <legend className="text-lg font-bold">Pertanyaan tambahan</legend>
      <p className="text-ink-soft">Tanyakan hanya yang dibutuhkan untuk melayani. Jangan menanyakan data kesehatan, keuangan, atau data anak.</p>
      {fields.map((field, index) => (
        <div className="grid gap-4 rounded-control border-2 border-rule p-4 sm:grid-cols-2" key={field.id}>
          <TextField className="sm:col-span-2" label="Pertanyaan" maxLength={80} onChange={(event) => change(field.id, { label: event.target.value })} value={field.label} />
          <TextField className="sm:col-span-2" help="Ditampilkan kepada pelanggan." label="Alasan ditanyakan" maxLength={160} onChange={(event) => change(field.id, { purpose: event.target.value })} value={field.purpose} />
          <SelectField label="Jenis jawaban" onChange={(event) => change(field.id, { type: event.target.value as ServiceField["type"] })} value={field.type}>
            <option value="SELECT">Pilihan</option>
            <option value="NUMBER">Angka</option>
            <option value="BOOLEAN">Ya atau tidak</option>
          </SelectField>
          <Checkbox checked={field.required} className="self-end" onChange={(event) => change(field.id, { required: event.target.checked })}>
            Wajib dijawab
          </Checkbox>
          {field.type === "SELECT" && <TextArea className="sm:col-span-2" help="Satu pilihan per baris." label="Pilihan jawaban" onChange={(event) => change(field.id, { optionLines: event.target.value })} value={field.optionLines} />}
          {field.type === "NUMBER" && (
            <>
              <TextField label="Nilai terkecil" onChange={(event) => change(field.id, { min: Number(event.target.value) })} type="number" value={field.min ?? 0} />
              <TextField label="Nilai terbesar" onChange={(event) => change(field.id, { max: Number(event.target.value) })} type="number" value={field.max ?? 0} />
            </>
          )}
          <div className="grid gap-2 sm:col-span-2">
            <FieldError error={errors[`fields.${index}`]} id={`pertanyaan-${field.id}`} />
            <Button className="justify-self-start" look="quiet" onClick={() => onChange(fields.filter((item) => item.id !== field.id))} size="small">
              Hapus pertanyaan
            </Button>
          </div>
        </div>
      ))}
      <FieldError error={errors.fields} id="pertanyaan" />
      {fields.length < LIMIT && (
        <Button
          className="justify-self-start"
          icon="plus"
          look="secondary"
          onClick={() => onChange([...fields, { id: Math.max(-1, ...fields.map((field) => field.id)) + 1, key: "", label: "", type: "SELECT", required: false, purpose: "", optionLines: "" }])}
          size="small"
        >
          Tambah pertanyaan
        </Button>
      )}
    </fieldset>
  );
}
