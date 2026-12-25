import { Checkbox, SelectField, TextField } from "./field";
import type { FieldValue, ServiceField } from "@/src/lib/api/types";

/** Reads structured answers from a submitted form; blanks are left out. */
export function readServiceFields(fields: ServiceField[], form: FormData) {
  const values: Record<string, FieldValue> = {};
  for (const field of fields) {
    const raw = form.get(`fields.${field.key}`);
    if (field.type === "BOOLEAN") values[field.key] = raw === "on";
    else if (typeof raw === "string" && raw !== "") values[field.key] = field.type === "NUMBER" ? Number(raw) : raw;
  }
  return values;
}

/** The configurable questions of a service. The purpose is always shown. */
export function ServiceFields({ fields, errors }: Readonly<{ fields: ServiceField[]; errors: Record<string, string> }>) {
  return fields.map((field) => {
    const name = `fields.${field.key}`;
    const common = { name, error: errors[name], help: field.purpose };
    if (field.type === "SELECT") {
      return (
        <SelectField {...common} defaultValue="" key={field.key} label={field.label} optional={!field.required} required={field.required}>
          <option value="">Pilih salah satu</option>
          {field.options?.map((option) => (
            <option key={option} value={option}>
              {option}
            </option>
          ))}
        </SelectField>
      );
    }
    if (field.type === "NUMBER") {
      return <TextField {...common} inputMode="numeric" key={field.key} label={field.label} max={field.max} min={field.min} optional={!field.required} required={field.required} step={1} type="number" />;
    }
    return (
      <Checkbox {...common} key={field.key} required={field.required}>
        {field.label}
      </Checkbox>
    );
  });
}
