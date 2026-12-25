import { SelectField } from "@/src/components/field";
import type { RecordStatus } from "@/src/lib/api/types";

export function ActiveField({ value, help, error }: Readonly<{ value: RecordStatus; help: string; error?: string }>) {
  return (
    <SelectField defaultValue={value} error={error} help={help} label="Status" name="status">
      <option value="ACTIVE">Aktif</option>
      <option value="INACTIVE">Nonaktif</option>
    </SelectField>
  );
}
