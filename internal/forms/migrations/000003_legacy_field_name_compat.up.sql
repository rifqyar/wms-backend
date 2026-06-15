-- ============================================================
-- Forms Module - Legacy field_name compatibility
-- ============================================================

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'forms'
          AND table_name = 'form_form_fields'
          AND column_name = 'field_name'
    ) THEN
        UPDATE forms.form_form_fields
        SET field_name = COALESCE(NULLIF(field_name, ''), field_key)
        WHERE field_name IS NULL OR field_name = '';

        ALTER TABLE forms.form_form_fields
        ALTER COLUMN field_name DROP NOT NULL;
    END IF;
END $$;
