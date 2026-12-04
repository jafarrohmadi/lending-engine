DROP TRIGGER IF EXISTS trg_journal_entries_have_lines ON journal_entries;
DROP TRIGGER IF EXISTS trg_journal_lines_balance ON journal_lines;
DROP FUNCTION IF EXISTS journal_entry_must_balance();
DROP INDEX IF EXISTS idx_journal_lines_entry_id;
ALTER TABLE journal_lines DROP CONSTRAINT IF EXISTS journal_lines_amount_non_negative;
ALTER TABLE journal_lines DROP CONSTRAINT IF EXISTS journal_lines_entry_type_check;
