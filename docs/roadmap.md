# Roadmap

Phase 1 (requirements PDF) is live at desk.claviq.com. This file tracks what comes next.
Build everything **SaaS-first**: per-tenant configuration, per-tenant credentials, nothing
hard-coded to Claviq's own business.

## Done after Phase 1
- **Recurring services** — items can be one-time, monthly, quarterly or yearly. On estimates they
  are listed separately with their period, excluded from the project total and milestones, and a
  "project + first year" figure is provided; on invoices the period is billed. Full conversion bills
  the first period with the project (`skip_recurring` to leave it off).
- **Template flexibility for AI-driven changes** — business-level `template_fields`, per-document
  `fields`, positioned per-document `sections`, `website`, an `update_business_settings` MCP tool,
  and `preview_template` against a real document. See `template-data.md`.

## Next
1. Production backups (daily pg_dump + storage, off the VPS).
2. Cloudflare R2 for files (`STORAGE_DRIVER=r2`).
3. House-rules Skill / plugin bundling the MCP connection with pricing and wording conventions.
4. Matching invoice design for each estimate template.

## Phase 2 — sending
SMS (Dialog), WhatsApp, sending documents directly; adds the `sent` status.

## Phase 3 — payments: payment.lk as a connector (designed, not built)
Decision: the first payment gateway (IPG) is **payment.lk**, which supports one-off and recurring
payments among other options. Payment links come with it. **Not implemented yet.**

Design — gateways are **connectors**, configured per tenant (SaaS: every business brings its own
merchant account; Claviq never pools funds):

- `payment_connectors` (tenant-scoped, RLS): `id, tenant_id, provider ('paymentlk', later
  'payhere', 'stripe', …), mode ('sandbox'|'live'), status, config jsonb (non-secret),
  credentials_encrypted bytea (AES-GCM, key derived from a dedicated secret, never returned by the
  API or MCP), created_at, updated_at`. One active connector per provider per tenant.
- Go interface in `internal/payments`:
  `CreatePaymentLink(invoice) → url`, `CreateSubscription(recurring items) → id`,
  `VerifyWebhook(req) → event`, `Refund(...)` (later). Each provider is one implementation;
  the domain layer only sees the interface.
- Webhooks: `POST /api/webhooks/payments/{connector_id}` — signature-verified per provider,
  idempotent (store provider event ids), writes `payments` rows and audit logs.
- New tables: `payments` (invoice_id, amount, provider_ref, status, raw event), later
  `subscriptions` linked to recurring estimate/invoice items so payment.lk recurring charges map
  to Claviq's recurring services.
- Statuses: invoices gain `paid` / `partially_paid`; estimates gain `accepted`.
- MCP: `create_payment_link` (owner-confirmed, like finalise), `get_payment_status`.
- Sandbox: use the payment.lk sandbox keys from the ledgerline project in local/dev only (never
  committed; read from env). Verify every endpoint and webhook against payment.lk's docs when
  this is built.

## Phase 4 — projects
Estimates/invoices → projects; project space with documents and uploads; AI uses them as context.

## Later
Google Drive export, client portal, time tracking, expenses, reporting, rate card, public signup,
subscription billing for Claviq Desk itself, user roles, MCP registry / connector directory listings.
