-- Versioned capability catalog, canonical roles, and least-privilege grants.
-- PRD roles map as OFFICER, SUPERVISOR, and ADMIN (global). LOCATION_ADMIN is
-- the scoped Administrator described in AGENTS.md section 4. Users refer to the
-- roles, so a rollback keeps them and the inserts must be repeatable.

INSERT INTO permissions (code, description) VALUES
    ('locations.manage', 'Mengelola lokasi'),
    ('services.manage', 'Mengelola layanan dan kapasitas'),
    ('schedules.manage', 'Mengelola jadwal rutin'),
    ('schedules.override', 'Menutup atau mengetatkan jadwal tanggal tertentu'),
    ('counters.manage', 'Mengelola loket'),
    ('counters.operate', 'Membuka dan menjalankan sesi loket'),
    ('queues.read', 'Melihat antrean lokasi dengan data tersamar'),
    ('queues.create_walkin', 'Mendaftarkan pelanggan di tempat'),
    ('queues.check_in', 'Membantu check-in di lokasi'),
    ('queues.call', 'Memanggil dan memanggil ulang'),
    ('queues.skip', 'Melewati tiket yang tidak menjawab'),
    ('queues.serve', 'Memulai dan menyelesaikan layanan'),
    ('queues.cancel', 'Membatalkan tiket dengan alasan'),
    ('queues.no_show', 'Menandai tidak hadir setelah pemulihan'),
    ('queues.restore', 'Memulihkan tiket yang dilewati'),
    ('queues.intervene', 'Intervensi pengecualian dan perpanjangan batas hadir'),
    ('queues.reassign', 'Memindahkan tiket terpanggil ke loket lain'),
    ('queues.recover', 'Menerbitkan ulang tautan tiket setelah verifikasi'),
    ('operations.read', 'Memantau operasional langsung'),
    ('reports.read', 'Melihat dan mengekspor laporan lokasi'),
    ('reports.read_own', 'Melihat laporan kinerja sendiri'),
    ('audit_logs.read', 'Melihat catatan audit dalam cakupan'),
    ('users.manage', 'Mengelola akun internal dalam cakupan') ON CONFLICT DO NOTHING;

INSERT INTO roles (id, code, name, global_scope) VALUES
    ('01980000-0000-7000-8000-000000000001', 'OFFICER', 'Petugas Loket', false),
    ('01980000-0000-7000-8000-000000000002', 'SUPERVISOR', 'Supervisor', false),
    ('01980000-0000-7000-8000-000000000003', 'LOCATION_ADMIN', 'Admin Lokasi', false),
    ('01980000-0000-7000-8000-000000000004', 'ADMIN', 'Administrator', true) ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission)
SELECT '01980000-0000-7000-8000-000000000001', code FROM permissions
WHERE code IN ('counters.operate', 'queues.read', 'queues.create_walkin', 'queues.check_in', 'queues.call', 'queues.skip',
               'queues.serve', 'queues.cancel', 'queues.no_show', 'queues.restore', 'reports.read_own') ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission)
SELECT '01980000-0000-7000-8000-000000000002', code FROM permissions
WHERE code NOT IN ('locations.manage', 'services.manage', 'schedules.manage', 'counters.manage', 'users.manage', 'reports.read_own') ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission)
SELECT role.id, permission.code FROM roles role CROSS JOIN permissions permission
WHERE role.code IN ('LOCATION_ADMIN', 'ADMIN') AND permission.code <> 'reports.read_own' ON CONFLICT DO NOTHING;

-- Group roles carry privileges; deployments grant them to login roles. Runtime
-- roles own nothing, so they can never run DDL.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'antrein_api') THEN CREATE ROLE antrein_api NOLOGIN; END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'antrein_worker') THEN CREATE ROLE antrein_worker NOLOGIN; END IF;
END $$;

GRANT USAGE ON SCHEMA public TO antrein_api, antrein_worker;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO antrein_api, antrein_worker;

GRANT INSERT, UPDATE ON organizations, locations, users, services, service_schedules, holidays, counters, counter_sessions,
    queue_sequences, queue_tickets, auth_session_families, auth_credentials, idempotency_keys, notifications TO antrein_api;
GRANT INSERT, DELETE ON user_locations, counter_services TO antrein_api;
GRANT DELETE ON service_schedules TO antrein_api;
-- Append-only for the API: history can be written but never altered.
GRANT INSERT ON queue_calls, queue_events, outbox_events, audit_logs TO antrein_api;

GRANT UPDATE ON queue_tickets, outbox_events, users TO antrein_worker;
GRANT INSERT ON queue_events, audit_logs, outbox_events, deletion_ledger, ticket_daily_aggregates TO antrein_worker;
GRANT INSERT, UPDATE ON realtime_scopes, notifications TO antrein_worker;
GRANT INSERT ON realtime_events TO antrein_worker;
GRANT UPDATE (ip_address, user_agent) ON audit_logs TO antrein_worker;
GRANT DELETE ON queue_tickets, queue_events, queue_calls, queue_sequences, notifications, idempotency_keys, outbox_events, realtime_events,
    realtime_scopes, audit_logs, ticket_daily_aggregates, deletion_ledger, legal_holds, auth_session_families, auth_credentials TO antrein_worker;
