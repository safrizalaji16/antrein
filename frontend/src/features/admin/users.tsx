"use client";

import { useState } from "react";

import { Button } from "@/src/components/button";
import { DataTable, type Column } from "@/src/components/data-table";
import { Checkbox, FieldError, SelectField, TextField } from "@/src/components/field";
import { ErrorNotice, Notice } from "@/src/components/notice";
import { PageTitle, Skeleton } from "@/src/components/states";
import { useLoad } from "@/src/lib/api/hooks";
import type { Location, RecordStatus, Role, RoleCode, User } from "@/src/lib/api/types";
import { internalExchange } from "@/src/lib/auth/client";
import { useSession } from "@/src/lib/auth/session";
import { formText } from "@/src/lib/form";
import { formatDateTime } from "@/src/lib/format";
import { recordStatusLabel } from "@/src/lib/labels";

import { ActiveField } from "./active-field";
import { FormDialog } from "./form-dialog";

const duties: Record<RoleCode, string> = {
  OFFICER: "Membuka loket, mendaftarkan di tempat, memanggil, dan melayani.",
  SUPERVISOR: "Memantau lokasi, menangani pengecualian, dan melihat laporan.",
  LOCATION_ADMIN: "Mengatur layanan, jadwal, dan loket di lokasinya.",
  ADMIN: "Mengelola seluruh lokasi, pengguna, dan pengaturan.",
};

function password(data: FormData) {
  return data.get("password") as string;
}

function UserForm({ user, roles, locations, onClose, onSaved }: Readonly<{ user: User | null; roles: Role[]; locations: Location[]; onClose: () => void; onSaved: () => void }>) {
  const [role, setRole] = useState<RoleCode>(user?.role ?? "OFFICER");
  const global = roles.find((item) => item.code === role)?.globalScope ?? false;
  return (
    <FormDialog
      onClose={onClose}
      onSaved={onSaved}
      read={(data) => ({
        name: formText(data, "name"),
        login: formText(data, "login"),
        role,
        locationIds: global ? [] : data.getAll("locationIds"),
        status: (formText(data, "status") || "ACTIVE") as RecordStatus,
        ...(user ? {} : { password: password(data) }),
      })}
      submitLabel={user ? "Simpan perubahan" : "Tambah pengguna"}
      target={user ? { method: "PUT", path: `/api/v1/admin/users/${user.id}` } : { method: "POST", path: "/api/v1/admin/users" }}
      title={user ? `Ubah ${user.name}` : "Tambah pengguna"}
    >
      {(errors) => (
        <>
          <TextField autoComplete="off" defaultValue={user?.name} error={errors.name} label="Nama" maxLength={120} name="name" />
          <TextField autoCapitalize="none" autoComplete="off" defaultValue={user?.login} error={errors.login} help="Huruf kecil, angka, titik, strip, atau garis bawah." label="Nama pengguna" maxLength={64} name="login" spellCheck={false} />
          {!user && <TextField autoComplete="new-password" error={errors.password} help="Minimal 12 karakter. Sampaikan langsung dan minta pengguna menggantinya setelah masuk." label="Kata sandi awal" maxLength={128} name="password" type="password" />}
          <SelectField error={errors.role} help={duties[role]} label="Peran" name="role" onChange={(event) => setRole(event.target.value as RoleCode)} value={role}>
            {roles.map((item) => (
              <option key={item.code} value={item.code}>
                {item.name}
              </option>
            ))}
          </SelectField>
          {global ? (
            <p>Peran ini mencakup semua lokasi.</p>
          ) : (
            <fieldset aria-describedby={errors.locationIds ? "lokasi-pengguna-error" : undefined} className="grid">
              <legend className="font-bold">Lokasi tugas</legend>
              {locations.map((location) => (
                <Checkbox defaultChecked={user?.locationIds.includes(location.id)} key={location.id} name="locationIds" value={location.id}>
                  {location.name}
                </Checkbox>
              ))}
              <FieldError error={errors.locationIds} id="lokasi-pengguna" />
            </fieldset>
          )}
          {user && <ActiveField error={errors.status} help="Pengguna nonaktif langsung dikeluarkan dari semua perangkat." value={user.status} />}
        </>
      )}
    </FormDialog>
  );
}

export function Users() {
  const { session, locations } = useSession();
  const { data, error, reload } = useLoad<User[]>("/api/v1/admin/users", internalExchange);
  const roles = useLoad<Role[]>("/api/v1/admin/roles", internalExchange);
  const [editing, setEditing] = useState<User | "new" | null>(null);
  const [resetting, setResetting] = useState<User | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const names = new Map(locations.map((location) => [location.id, location.name]));
  const columns: Column<User>[] = [
    {
      key: "name",
      label: "Pengguna",
      lead: true,
      cell: (row) => (
        <span className="grid">
          <span className="text-lg font-bold">{row.name}</span>
          <span className="text-base text-ink-soft">{row.login}</span>
        </span>
      ),
    },
    { key: "role", label: "Peran", cell: (row) => row.roleName },
    { key: "locations", label: "Lokasi", cell: (row) => (row.role === "ADMIN" ? "Semua lokasi" : row.locationIds.map((id) => names.get(id) ?? "Lokasi nonaktif").join(", ")) },
    { key: "last", label: "Terakhir masuk", cell: (row) => (row.lastLoginAt ? formatDateTime(row.lastLoginAt) : "Belum pernah") },
    { key: "status", label: "Status", cell: (row) => recordStatusLabel[row.status] },
    {
      key: "actions",
      label: "",
      cell: (row) => (
        <span className="flex flex-wrap items-center gap-x-1 md:justify-end xl:flex-row-reverse xl:flex-nowrap xl:justify-start">
          <Button look="secondary" onClick={() => setEditing(row)} size="small">
            Ubah<span className="sr-only"> {row.name}</span>
          </Button>
          {row.id !== session.user.id && row.status === "ACTIVE" && (
            <Button look="quiet" onClick={() => setResetting(row)} size="small">
              Atur ulang sandi<span className="sr-only"> {row.name}</span>
            </Button>
          )}
        </span>
      ),
    },
  ];
  return (
    <div className="grid gap-6">
      <PageTitle
        actions={
          <Button disabled={!roles.data} icon="plus" onClick={() => setEditing("new")}>
            Tambah pengguna
          </Button>
        }
        title="Pengguna"
      />
      {message && (
        <Notice live tone="success">
          <p className="font-bold">{message}</p>
        </Notice>
      )}
      {(error ?? roles.error) && (
        <ErrorNotice
          error={error ?? roles.error}
          onRetry={() => {
            reload();
            roles.reload();
          }}
        />
      )}
      {!data && !error && <Skeleton label="Memuat pengguna" />}
      {data && <DataTable caption="Daftar pengguna" columns={columns} rowKey={(row) => row.id} rows={data} />}
      {editing && roles.data && (
        <UserForm
          locations={locations}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            setMessage("Data pengguna disimpan.");
            reload();
          }}
          roles={roles.data}
          user={editing === "new" ? null : editing}
        />
      )}
      {resetting && (
        <FormDialog
          onClose={() => setResetting(null)}
          onSaved={() => {
            setMessage(`Kata sandi ${resetting.name} diganti dan semua sesinya ditutup.`);
            setResetting(null);
          }}
          read={(data) => ({ password: password(data) })}
          submitLabel="Atur ulang sandi"
          target={{ method: "POST", path: `/api/v1/admin/users/${resetting.id}/reset-password` }}
          title={`Atur ulang sandi ${resetting.name}`}
        >
          {(errors) => <TextField autoComplete="new-password" error={errors.password} help="Minimal 12 karakter. Sampaikan langsung kepada pengguna." label="Kata sandi baru" maxLength={128} name="password" type="password" />}
        </FormDialog>
      )}
    </div>
  );
}
