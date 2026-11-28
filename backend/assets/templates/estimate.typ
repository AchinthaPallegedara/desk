// Claviq Desk — default estimate template.
// Data: data.json (see docs/template-data.md). All money values arrive pre-formatted.
#let data = json("data.json")
#let doc = data.doc
#let issuer = data.issuer
#let customer = data.customer

#let ink = rgb("#111827")
#let muted = rgb("#6b7280")
#let accent = rgb("#1e3a5f")
#let rule = rgb("#e5e7eb")
#let soft = rgb("#f5f7fa")

#set document(title: doc.title + " " + doc.number, author: issuer.name)
#set page(
  paper: "a4",
  margin: (x: 18mm, top: 16mm, bottom: 20mm),
  footer: context [
    #set text(7.5pt, fill: muted)
    #line(length: 100%, stroke: 0.5pt + rule)
    #v(-4pt)
    #issuer.name
    #if issuer.reg_no != "" [ · Reg. No. #issuer.reg_no ]
    #if issuer.tax_reg_no != "" [ · VAT #issuer.tax_reg_no ]
    #h(1fr)
    #doc.number · Page #counter(page).display("1 of 1", both: true)
  ],
  background: if doc.is_draft {
    rotate(-32deg, text(110pt, weight: "bold", fill: rgb(17, 24, 39, 14))[DRAFT])
  },
)
#set text(font: ("Poppins", "Libertinus Serif"), size: 9pt, fill: ink)
#set par(leading: 0.55em, spacing: 0.9em)

#let caption(body) = text(7.5pt, weight: "medium", fill: muted, body)
// Section headings stick to the block that follows them (never orphaned at a page end).
#let section(title) = block(sticky: true, above: 14pt, below: 5pt, text(10pt, weight: "semibold", title))

// Markdown-lite for sections: "## Subheading", "- bullet", "**bold**", other lines = paragraphs.
#let inline(t) = t.split("**").enumerate().map(((i, p)) => if calc.odd(i) { strong(p) } else { p }).join()
#let md(body) = {
  let bullets = ()
  for l in body.split("\n").map(l => l.trim()) {
    if l.starts-with("- ") { bullets.push(inline(l.slice(2))); continue }
    if bullets.len() > 0 { list(..bullets); bullets = () }
    if l.starts-with("## ") { block(sticky: true, above: 8pt, below: 4pt, text(9pt, weight: "semibold", l.slice(3))) }
    else if l != "" { par(inline(l)) }
  }
  if bullets.len() > 0 { list(..bullets) }
}
// Per-document sections, placed by position (before_items | after_items | end).
#let sections-at(pos) = for s in data.sections.filter(s => s.position == pos) {
  section(s.title)
  block(text(8.5pt, md(s.body)))
}
#let joined(sep, ..parts) = parts.pos().filter(p => p != "").join(sep, default: "")
#let lines(..parts) = parts.pos().filter(p => p != "" and p != none).join(linebreak(), default: [])

// ---------- header ----------
#grid(
  columns: (1fr, auto),
  gutter: 12pt,
  [
    #if issuer.logo != "" {
      image(issuer.logo, height: 15mm)
    } else {
      text(15pt, weight: "semibold", fill: accent, issuer.name)
    }
    #v(4pt)
    #text(8pt, fill: muted, lines(
      if issuer.logo != "" { issuer.name } else { "" },
      issuer.address,
      joined(" · ", issuer.phone, issuer.email, issuer.website),
      data.fields.at("tagline", default: ""),
    ))
  ],
  align(right)[
    #text(22pt, weight: "semibold", fill: accent, doc.title)
    #v(2pt)
    #text(10pt, weight: "medium", doc.number)
    #if doc.revision > 0 [ #text(8pt, fill: muted)[ (rev. #doc.revision)] ]
  ],
)

#v(10pt)
#line(length: 100%, stroke: 0.5pt + rule)
#v(6pt)

// ---------- parties & dates ----------
#grid(
  columns: (1fr, auto),
  gutter: 12pt,
  [
    #caption[Prepared for]
    #v(-2pt)
    #text(10.5pt, weight: "semibold", customer.name)
    #if customer.company != "" [ \ #customer.company ]
    #text(8.5pt, fill: muted)[
      #if customer.address != "" [ \ #customer.address ]
      #if customer.phone != "" or customer.email != "" [ \ #joined(" · ", customer.phone, customer.email) ]
      #if customer.tax_reg_no != "" [ \ VAT #customer.tax_reg_no ]
    ]
  ],
  align(right, table(
    columns: 2,
    stroke: none,
    align: (right, left),
    inset: (x: 4pt, y: 2.5pt),
    caption[Date], doc.issue_date,
    ..if doc.valid_until != "" { (caption[Valid until], doc.valid_until) },
    caption[Currency], doc.currency,
  )),
)

#if doc.subject != "" {
  v(8pt)
  text(11pt, weight: "semibold", doc.subject)
}

#v(8pt)
#sections-at("before_items")

// ---------- line items ----------
#let item-table(rows) = table(
  columns: (auto, 1fr, auto, auto, auto, auto),
  stroke: (x, y) => if y == 0 { (bottom: 0.8pt + accent) } else { (bottom: 0.4pt + rule) },
  fill: (x, y) => if y == 0 { soft },
  inset: (x: 5pt, y: 6pt),
  align: (x, y) => if x >= 2 { right + horizon } else { left + horizon },
  table.header(
    caption[\#], caption[Description], caption[Qty], caption[Unit price], caption[Tax], caption[Amount],
  ),
  ..rows.map(it => (
    text(fill: muted, str(it.no)),
    [#it.description
      #if it.discount != "" { linebreak(); text(7.5pt, fill: muted)[Discount #it.discount] }
      #if it.period != "" { linebreak(); text(7.5pt, fill: muted)[Billed #it.recurrence] }],
    it.quantity,
    it.unit_price,
    text(fill: muted, if it.tax != "" { it.tax } else { "—" }),
    text(weight: "medium", it.amount),
  )).flatten(),
)

#item-table(data.items)

// ---------- totals ----------
#v(4pt)
#align(right, block(width: 62mm, table(
  columns: (1fr, auto),
  stroke: none,
  inset: (x: 4pt, y: 3pt),
  align: (left, right),
  [Subtotal], data.totals.subtotal,
  ..if data.totals.discount != "" { ([Discount], [− #data.totals.discount]) },
  ..data.totals.taxes.map(t => ([#t.name (#t.rate%)], t.amount)).flatten(),
  table.hline(stroke: 0.8pt + accent),
  text(weight: "semibold")[Total (#doc.currency)], text(11pt, weight: "semibold", data.totals.total),
)))

// ---------- recurring services (not in the total) ----------
#if data.recurring.len() > 0 {
  section[Recurring services]
  block(sticky: true, below: 4pt, text(8pt, fill: muted)[Billed per period and not included in the project total above.])
  item-table(data.recurring.map(it => it + (amount: it.amount + " " + it.period)))
  align(right, text(9pt)[Project total + first year of services: *#doc.currency #data.totals.first_year_total*])
}

// ---------- optional add-ons ----------
#if data.addons.len() > 0 {
  section[Optional add-ons]
  block(sticky: true, below: 4pt, text(8pt, fill: muted)[Priced separately and not included in the total above.])
  item-table(data.addons)
  align(right, text(8.5pt, fill: muted)[Add-ons total: #data.addons_total])
}

// ---------- payment schedule ----------
#if data.milestones.len() > 0 {
  section[Payment schedule]
  block(breakable: false)[
    #table(
      columns: (1fr, auto, auto, auto),
      stroke: (x, y) => if y == 0 { (bottom: 0.8pt + accent) } else { (bottom: 0.4pt + rule) },
      fill: (x, y) => if y == 0 { soft },
      inset: (x: 5pt, y: 6pt),
      align: (x, y) => if x >= 1 { right + horizon } else { left + horizon },
      table.header(caption[Milestone], caption[Share], caption[Due], caption[Amount]),
      ..data.milestones.map(m => (
        [#m.name #if m.note != "" { linebreak(); text(7.5pt, fill: muted, m.note) }],
        m.percent + "%",
        if m.due_date != "" { m.due_date } else { "—" },
        text(weight: "medium", m.amount),
      )).flatten(),
    )
  ]
}

#sections-at("after_items")

// ---------- notes, bank, terms ----------
#if doc.notes != "" {
  section[Notes]
  block(text(8.5pt, doc.notes))
}

#if data.bank != none {
  v(14pt)
  block(breakable: false, fill: soft, inset: 8pt, radius: 3pt, width: 100%)[
    #text(9pt, weight: "semibold")[Bank details]
    #v(2pt)
    #set text(8.5pt)
    #grid(
      columns: (auto, 1fr),
      column-gutter: 14pt,
      row-gutter: 4pt,
      text(fill: muted)[Account name], data.bank.account_name,
      text(fill: muted)[Account number], data.bank.account_number,
      text(fill: muted)[Bank], joined(", ", data.bank.bank, data.bank.branch),
      ..if data.bank.swift != "" { (text(fill: muted)[SWIFT], data.bank.swift) },
    )
  ]
}

#if doc.terms != "" {
  section[Terms and conditions]
  block(text(8pt, fill: rgb("#374151"), doc.terms))
}

#sections-at("end")
