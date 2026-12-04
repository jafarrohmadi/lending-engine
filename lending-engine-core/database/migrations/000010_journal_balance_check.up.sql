-- The ledger is double-entry: in every journal entry the debits must equal the credits. Until now
-- only the Go code that builds entries kept this true. The database now refuses, at commit, any
-- transaction that leaves an entry unbalanced or without lines. The check is deferred so the
-- entry and its lines can be inserted one statement at a time inside the same transaction.

-- Report entries that are already unbalanced. They are not changed (corrections are reversal
-- entries, never edits); the triggers below only check entries touched from now on.
DO $$
DECLARE
    bad INT;
BEGIN
    SELECT count(*) INTO bad FROM (
        SELECT e.id
        FROM journal_entries e
        LEFT JOIN journal_lines l ON l.entry_id = e.id
        GROUP BY e.id
        HAVING count(l.id) = 0
            OR COALESCE(sum(l.amount) FILTER (WHERE l.entry_type = 'DEBIT'), 0)
               <> COALESCE(sum(l.amount) FILTER (WHERE l.entry_type = 'CREDIT'), 0)
    ) x;
    IF bad > 0 THEN
        RAISE WARNING '% existing journal entries are unbalanced or have no lines; they are left as they are. Find them with the query in 000010_journal_balance_check.up.sql', bad;
    END IF;
END
$$;

-- New and changed lines must name a side and carry a non-negative amount. NOT VALID: existing
-- rows are not rechecked, so the migration cannot fail on old data.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'journal_lines_entry_type_check') THEN
        ALTER TABLE journal_lines ADD CONSTRAINT journal_lines_entry_type_check
            CHECK (entry_type IN ('DEBIT', 'CREDIT')) NOT VALID;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'journal_lines_amount_non_negative') THEN
        ALTER TABLE journal_lines ADD CONSTRAINT journal_lines_amount_non_negative
            CHECK (amount >= 0) NOT VALID;
    END IF;
END
$$;

CREATE INDEX IF NOT EXISTS idx_journal_lines_entry_id ON journal_lines (entry_id);

CREATE OR REPLACE FUNCTION journal_entry_must_balance() RETURNS trigger AS $$
DECLARE
    ids   VARCHAR(50)[];
    eid   VARCHAR(50);
    lines INT;
    debit NUMERIC;
    credit NUMERIC;
BEGIN
    IF TG_TABLE_NAME = 'journal_entries' THEN
        ids := ARRAY[NEW.id];
    ELSIF TG_OP = 'INSERT' THEN
        ids := ARRAY[NEW.entry_id];
    ELSIF TG_OP = 'DELETE' THEN
        ids := ARRAY[OLD.entry_id];
    ELSE
        ids := ARRAY[NEW.entry_id, OLD.entry_id];
    END IF;

    FOREACH eid IN ARRAY ids LOOP
        -- The entry itself was removed in the same transaction: nothing left to balance.
        CONTINUE WHEN NOT EXISTS (SELECT 1 FROM journal_entries WHERE id = eid);

        SELECT count(*),
               COALESCE(sum(amount) FILTER (WHERE entry_type = 'DEBIT'), 0),
               COALESCE(sum(amount) FILTER (WHERE entry_type = 'CREDIT'), 0)
          INTO lines, debit, credit
          FROM journal_lines
         WHERE entry_id = eid;

        IF lines = 0 THEN
            RAISE EXCEPTION 'journal entry % has no lines', eid USING ERRCODE = 'check_violation';
        END IF;
        IF debit <> credit THEN
            RAISE EXCEPTION 'journal entry % is unbalanced: debits %, credits %', eid, debit, credit
                USING ERRCODE = 'check_violation';
        END IF;
    END LOOP;
    RETURN NULL;
END
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_journal_lines_balance ON journal_lines;
CREATE CONSTRAINT TRIGGER trg_journal_lines_balance
    AFTER INSERT OR UPDATE OR DELETE ON journal_lines
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION journal_entry_must_balance();

DROP TRIGGER IF EXISTS trg_journal_entries_have_lines ON journal_entries;
CREATE CONSTRAINT TRIGGER trg_journal_entries_have_lines
    AFTER INSERT ON journal_entries
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION journal_entry_must_balance();
