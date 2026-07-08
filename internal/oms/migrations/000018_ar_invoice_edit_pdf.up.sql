-- AR invoice editing and approved PDF snapshot metadata.

ALTER TABLE oms.ar_invoices
    ADD COLUMN IF NOT EXISTS due_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS payment_terms VARCHAR(100),
    ADD COLUMN IF NOT EXISTS notes TEXT,
    ADD COLUMN IF NOT EXISTS pdf_document_id UUID,
    ADD COLUMN IF NOT EXISTS pdf_status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    ADD COLUMN IF NOT EXISTS pdf_generated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS pdf_error TEXT;

CREATE INDEX IF NOT EXISTS idx_ar_invoices_pdf_document
    ON oms.ar_invoices(tenant_id, pdf_document_id)
    WHERE pdf_document_id IS NOT NULL;
