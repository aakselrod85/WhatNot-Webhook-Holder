-- channel, stream, break, event, whatnot_show and stream_whatnot_show moved to mobwebapp's database (2026-11-26).
-- Tables that stay here keep their id columns but can no longer reference them: a show created in mobwebapp has
-- no row in the old tables. The one-off copy script (cmd/copy_to_mobwebapp, phase 3) dropped these foreign keys on
-- production; this does the same for databases built from migrations or restored from an older dump.
-- Safe to re-run: it drops whatever such keys exist and does nothing when there are none.
DO $$
DECLARE
    old_tables regclass[];
    fk record;
BEGIN
    SELECT array_agg(t) INTO old_tables
    FROM (SELECT to_regclass(n) AS t
          FROM unnest(ARRAY['public.channel', 'public.stream', 'public.break', 'public.event',
                            'public.whatnot_show', 'public.stream_whatnot_show']) AS n) s
    WHERE t IS NOT NULL;

    IF old_tables IS NULL THEN
        RETURN;
    END IF;

    FOR fk IN
        SELECT c.conrelid::regclass AS tbl, c.conname AS name
        FROM pg_constraint c
        WHERE c.contype = 'f'
          AND c.confrelid = ANY (old_tables)
          AND NOT (c.conrelid = ANY (old_tables))
    LOOP
        EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', fk.tbl, fk.name);
    END LOOP;
END $$;
