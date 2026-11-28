package domain

// TemplateGuide is served to AI clients (get_template_guide) and mirrored in
// docs/template-data.md. Keep both in sync with RenderData.
const TemplateGuide = `# Claviq Desk template guide

Templates are Typst (https://typst.app/docs) files. One template renders every
document of its type; per-document values arrive in data.json. You can change
anything about a template — layout, wording, colours, fonts, section order,
which data is shown — by saving new Typst source with update_template (each save
is a new, restorable version).

## Loading data
    #let data = json("data.json")

## data.json
Money values are PRE-FORMATTED strings ("1,026,600.00"). Dates are formatted
("26 Nov 2026"). Missing optional values are "" (empty string) — except
data.bank, which is none when there is no bank account.

doc:        kind ("estimate"|"invoice"), title ("Estimate"|"Invoice"), subject (document title, may be ""),
            number ("EST-2026-0001", or "DRAFT"), revision (int), is_draft (bool),
            issue_date, valid_until (estimates), due_date (invoices), currency ("LKR"),
            terms (multi-line), notes, estimate_number (invoices created from an estimate)
issuer:     name, legal_name, reg_no, tax_reg_no, address, phone, email, website,
            logo (file name to pass to image(), or "" when there is no logo)
customer:   name, company, address, phone, email, tax_reg_no
items:      array of { no (int), description, quantity, unit_price,
            amount (quantity × unit price, BEFORE discount and tax — an amount column adds up to totals.subtotal),
            discount ("10% (−20,000.00)" | "−5,000.00" | ""), discount_amount ("20,000.00" | ""),
            net (amount − discount, before tax), tax ("VAT 18%" | ""),
            recurrence ("" | "monthly" | "quarterly" | "yearly"), period ("" | "/ month" | "/ quarter" | "/ year") }
            Show the line discount as a note under the line; it is subtracted once, in totals.discount.
            On INVOICES a recurring item is billed for the period: it is an ordinary item and is in the total.
recurring:  ESTIMATES only — recurring services (hosting, maintenance, retainers). Same shape as items.
            They are NOT in totals.total; print their price with item.period, e.g. "10,000.00 / year".
addons:     same shape as items — optional or separately priced extras NOT included in the total
            (estimates only; may be empty; an add-on can also have a period)
addons_total: total of add-ons incl. tax ("" when none)
totals:     subtotal, discount ("" when none), taxes: [{ name, rate, amount }], tax, total,
            recurring: [{ recurrence, period ("/ year"), net, tax, total (incl. tax) }]   (estimates),
            first_year_total: total + every recurring service for its first 12 months ("" when none)
milestones: array of { name, note, percent ("30"), amount, due_date } (estimates; may be empty;
            amounts are shares of totals.total — recurring services are not part of milestones)
bank:       { account_name, account_number, bank, branch, swift } or none
fields:     object of custom text values: the business's template fields overlaid with this
            document's fields. Keys are snake_case. ALWAYS read with a default:
                data.fields.at("tagline", default: "")
sections:   array of { title, body, position } — extra blocks added per document.
            position: "before_items" (after the details block), "after_items" (after totals/payments),
            or "end" (after terms). body uses markdown-lite: "## Subheading", "- bullet", "**bold**";
            other lines become paragraphs.

## Making changes the owner asks for
- Design, wording, colours, fonts, spacing, order of sections: edit the Typst source.
- A new piece of information the template should print:
    * same for every document (tagline, website, licence no., signatory) → set it as a business
      template field with update_business_settings (template_fields), then print
      data.fields.at("key", default: "") in the template;
    * specific to one document (quotation no., delivery time, project code) → set it in that
      estimate/invoice's fields, and print it the same way.
- Extra content for one document (overview, scope, timeline, exclusions) → that document's sections,
  with the position where it should appear. Templates render each position in place.
- Before switching a real document to a new design, try it with preview_template and a document id.

## Sandbox rules
- Only main.typ, data.json and the logo file are readable. No other files.
- No packages: #import "@preview/..." is rejected. Write layouts inline.
- Rendering must finish within 15 seconds.
- Every save is compiled first; compile errors are returned verbatim. Previews and that check use
  sample customer/items/milestones/sections but the business's REAL issuer details, fields, logo
  and bank account.

## Fonts
- Call list_fonts first. Poppins is always available. Use add_google_font for others.
- Always give fallbacks so a missing font never breaks a PDF:
    #set text(font: ("Poppins", "Libertinus Serif"))

## Conventions (house style)
- A4, margins ~18–22mm, body 9–10pt.
- Show "DRAFT" prominently when doc.is_draft (e.g. a page background watermark).
- Branding: image(data.issuer.logo) when issuer.logo != "", otherwise issuer.name.
- Header: logo or name, contact details; document title, number, revision (if > 0).
- Show customer block, dates, item table, totals (with each tax line), recurring services with their
  period, add-ons (labelled as not in the total), payment schedule, bank details, terms, sections.
- Page footer: business name, registration/VAT numbers, "number · Page X of Y".
- Use block(sticky: true) on headings and block(breakable: false) for small blocks (bank details)
  so nothing is orphaned across a page break. Tables break automatically; repeat table.header.

Start from get_template on the current default template and modify it — it covers every field.`
