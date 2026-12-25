-- Group roles are cluster-wide and may be shared, so only privileges are removed.
-- Role and permission rows stay, because users refer to them.
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM antrein_api, antrein_worker;
REVOKE USAGE ON SCHEMA public FROM antrein_api, antrein_worker;
DELETE FROM role_permissions;
