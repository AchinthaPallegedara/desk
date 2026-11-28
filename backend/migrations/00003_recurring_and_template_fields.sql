-- +goose Up
-- Recurring services and template flexibility.

-- Line-item billing frequency. On estimates, recurring items are shown separately and
-- are not part of the project total; on invoices they are billed for the period.
ALTER TABLE estimate_items
  ADD COLUMN recurrence text NOT NULL DEFAULT 'none'
  CHECK (recurrence IN ('none','monthly','quarterly','yearly'));
ALTER TABLE invoice_items
  ADD COLUMN recurrence text NOT NULL DEFAULT 'none'
  CHECK (recurrence IN ('none','monthly','quarterly','yearly'));

-- Free-form data for templates.
--   tenants.template_fields : business-level values (tagline, website label, ...)
--   *.fields                : per-document values (quotation no., delivery time, ...)
--   *.sections              : extra titled sections with a position in the layout
ALTER TABLE tenants
  ADD COLUMN website text,
  ADD COLUMN template_fields jsonb NOT NULL DEFAULT '{}'
  CHECK (jsonb_typeof(template_fields) = 'object');

ALTER TABLE estimates
  ADD COLUMN fields jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(fields) = 'object'),
  ADD COLUMN sections jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(sections) = 'array');
ALTER TABLE invoices
  ADD COLUMN fields jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(fields) = 'object'),
  ADD COLUMN sections jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(sections) = 'array');

-- +goose Down
ALTER TABLE invoices DROP COLUMN sections, DROP COLUMN fields;
ALTER TABLE estimates DROP COLUMN sections, DROP COLUMN fields;
ALTER TABLE tenants DROP COLUMN template_fields, DROP COLUMN website;
ALTER TABLE invoice_items DROP COLUMN recurrence;
ALTER TABLE estimate_items DROP COLUMN recurrence;
