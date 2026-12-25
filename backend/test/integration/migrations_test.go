package integration

import (
	"testing"

	"github.com/safrizalaji16/antrein/backend/internal/platform/bootstrap"
	"github.com/safrizalaji16/antrein/backend/test/harness"
)

// schema describes every object, constraint, grant and catalog row that the
// migrations create.
const schema = `
	SELECT string_agg(line, E'\n' ORDER BY line) FROM (
		SELECT concat_ws(' ', 'column', table_name, column_name, data_type, is_nullable, column_default) FROM information_schema.columns WHERE table_schema = 'public'
		UNION ALL SELECT concat_ws(' ', 'constraint', conrelid::regclass, conname, pg_get_constraintdef(oid)) FROM pg_constraint WHERE connamespace = 'public'::regnamespace
		UNION ALL SELECT concat_ws(' ', 'index', indexdef) FROM pg_indexes WHERE schemaname = 'public'
		UNION ALL SELECT concat_ws(' ', 'grant', grantee, table_name, privilege_type) FROM information_schema.role_table_grants WHERE table_schema = 'public'
		UNION ALL SELECT concat_ws(' ', 'role', r.code, p.permission) FROM roles r JOIN role_permissions p ON p.role_id = r.id
	) AS object (line)`

func TestMigrationsRollBackAndReapply(t *testing.T) {
	t.Parallel()
	env := harness.New(t)
	before := harness.Value[string](env, schema)
	migrator, err := bootstrap.Migrator(env.Owner.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = migrator.Close() }()
	version, dirty, err := migrator.Version()
	if err != nil || dirty {
		t.Fatalf("version = %d, dirty = %t, error = %v", version, dirty, err)
	}
	// Each step must also apply on top of every older version.
	for step := range int(version) {
		if err := migrator.Steps(-(step + 1)); err != nil {
			t.Fatalf("roll back %d: %v", step+1, err)
		}
		if err := migrator.Up(); err != nil {
			t.Fatalf("reapply %d: %v", step+1, err)
		}
	}
	if after := harness.Value[string](env, schema); after != before {
		t.Error("the reapplied schema differs")
	}
	if err := migrator.Down(); err != nil {
		t.Fatal(err)
	}
	if left := harness.Value[int](env, `SELECT count(*)::int FROM information_schema.tables WHERE table_schema = 'public' AND table_name <> 'schema_migrations'`); left != 0 {
		t.Errorf("%d tables remain after a complete rollback", left)
	}
}
