// Template de CV do Professional Hub — v2.
// Muda da v1 só o espaço entre o título de cada item e o que vem abaixo: lá eles se tocavam.
// Coluna única, fonte embutida do Typst, texto real (sem tabelas nem imagens).
// Os dados vêm de `data.json` (nunca de concatenação de texto). Campo vazio some
// com o rótulo; seção sem conteúdo some com o título (BR-016).

#let data = json("data.json")

// ---------- normalização: "", null, "N/A" e "-" valem como vazio ----------
#let clean(v) = {
  if type(v) == int or type(v) == float { return str(v) }
  if type(v) != str { return none }
  let t = v.replace(regex("\s+"), " ").trim()
  if t == "" or lower(t) in ("n/a", "-", "null") { none } else { t }
}
#let get(d, k) = if type(d) == dictionary { d.at(k, default: none) } else { none }
#let field(d, k) = clean(get(d, k))
#let strs(v) = if type(v) == array { v.map(clean).filter(x => x != none) } else { () }
#let dicts(v) = if type(v) == array { v.filter(x => type(x) == dictionary) } else { () }
#let join(parts, sep) = parts.filter(x => x != none).join(sep)

#let lang = if field(data, "lang") == "en" { "en" } else { "pt" }
#let titles = if lang == "en" {
  (summary: "Professional Summary", experience: "Work Experience", projects: "Projects", education: "Education",
   skills: "Skills", certifications: "Certifications", languages: "Languages", present: "Present")
} else {
  (summary: "Resumo Profissional", experience: "Experiência Profissional", projects: "Projetos", education: "Formação Acadêmica",
   skills: "Habilidades", certifications: "Certificações", languages: "Idiomas", present: "Presente")
}

#let name = field(data, "name")
#set document(title: if name != none { name + " – " + (if lang == "en" { "Resume" } else { "Currículo" }) } else { "Currículo" },
  author: if name != none { name } else { () })
// Passo de compactação `_fit` (0 a 3), escolhido pelo navegador para o currículo
// caber em 1 página (regra de 1 página do CONTRACT.md). Não faz parte dos dados do
// agente: o navegador o injeta só na hora de compilar. 0 é o visual padrão.
#let fit = { let f = get(data, "_fit"); if type(f) == int and f >= 0 { calc.min(f, 3) } else { 0 } }
#let fit-size = (10.5pt, 10pt, 9.5pt, 9.5pt).at(fit)
#let fit-mx = (1.8cm, 1.6cm, 1.5cm, 1.4cm).at(fit)
#let fit-my = (1.6cm, 1.4cm, 1.2cm, 1.0cm).at(fit)
#let fit-gap = (1.0, 0.85, 0.7, 0.55).at(fit) // escala dos espaçamentos

#set page(paper: "a4", margin: (x: fit-mx, y: fit-my))
#set text(font: "Libertinus Serif", size: fit-size, lang: lang)
#set par(justify: false, leading: 0.55em * fit-gap, spacing: 0.7em * fit-gap)
#set list(indent: 0.6em, body-indent: 0.5em, spacing: 0.45em * fit-gap)
// A linha vem acima do título: ela separa as seções, e o título fica junto do
// próprio conteúdo. `sticky` garante que os dois não se separem na quebra de página.
#show heading.where(level: 1): it => block(above: 1.1em * fit-gap, below: 0.6em * fit-gap, sticky: true,
  stack(spacing: 0.6em * fit-gap,
    line(length: 100%, stroke: 0.5pt),
    text(weight: "bold", size: fit-size + 1pt, it.body)))

#let section(title, body) = {
  heading(level: 1, title)
  body
}

// Período: "início – fim"; sem fim, só o início; `current: true` vira "Presente".
#let period(d) = {
  let s = field(d, "start")
  let e = if get(d, "current") == true { titles.present } else { field(d, "end") }
  if s != none and e != none { s + " – " + e } else if s != none { s } else { e }
}
// Linha com texto à esquerda e período à direita; some o período se vazio. O período
// nunca quebra de linha (box): se não couber ao lado, o cargo quebra antes dele.
#let row(left, right) = if right != none { [#left #h(1fr) #box(right)] } else { left }

// ---------- cabeçalho ----------
#let link-text(u) = u.replace(regex("^https?://(www\.)?"), "").trim("/", at: end)
// Duas linhas: contato e links. Links na mesma linha de contato quebram no meio
// de um endereço quando a linha é longa, e o analisador perde o link.
#let contact-items = (field(data, "email"), field(data, "phone"), field(data, "location")).filter(x => x != none)
#let link-items = {
  let items = ()
  for l in dicts(get(data, "links")) {
    let url = field(l, "url")
    if url != none { items.push(box(link(if url.starts-with("http") { url } else { "https://" + url })[#link-text(url)])) }
  }
  items
}
#if name != none { align(center, text(size: 20pt, weight: "bold", name)) }
#if contact-items.len() > 0 { align(center, contact-items.join([ | ])) }
#if link-items.len() > 0 { align(center, link-items.join([ | ])) }

// ---------- resumo ----------
#let summary = field(data, "summary")
#if summary != none { section(titles.summary, summary) }

// ---------- experiência ----------
#let experience = dicts(get(data, "experience")).filter(e => field(e, "role") != none or field(e, "company") != none)
#if experience.len() > 0 {
  section(titles.experience, {
    for e in experience {
      let head = join((field(e, "role"), field(e, "company"), field(e, "location")), ", ")
      block(breakable: false, above: 0.8em * fit-gap, below: 0.6em * fit-gap, row(strong(head), period(e)))
      let bullets = strs(get(e, "bullets"))
      if bullets.len() > 0 { list(..bullets) }
    }
  })
}

// ---------- projetos ----------
#let projects = dicts(get(data, "projects")).filter(p => field(p, "name") != none)
#if projects.len() > 0 {
  section(titles.projects, {
    for p in projects {
      let url = field(p, "url")
      // Link em linha própria: ao lado do nome, empurraria o período para a linha de
      // baixo. `lang: "en"` evita o hífen repetido que o português põe na quebra.
      block(breakable: false, above: 0.8em * fit-gap, below: 0.6em * fit-gap, {
        row(strong(field(p, "name")), period(p))
        if url != none and link-text(url) != "" {
          linebreak()
          text(lang: "en", link(if url.starts-with("http") { url } else { "https://" + url }, link-text(url)))
        }
      })
      let description = field(p, "description")
      if description != none { description }
      let bullets = strs(get(p, "bullets"))
      if bullets.len() > 0 { list(..bullets) }
    }
  })
}

// ---------- formação ----------
#let education = dicts(get(data, "education")).filter(e => field(e, "institution") != none or field(e, "degree") != none)
#if education.len() > 0 {
  section(titles.education, {
    for e in education {
      // Instituição na primeira linha, curso na segunda: o analisador separa melhor.
      let degree = join((field(e, "degree"), field(e, "field")), " – ")
      let head = join((field(e, "institution"), field(e, "location")), ", ")
      block(breakable: false, above: 0.8em * fit-gap, below: 0.6em * fit-gap, {
        if head != none { row(strong(head), period(e)) } else if period(e) != none { align(right, period(e)) }
        if degree != none { if head != none { linebreak() }; degree }
      })
      let details = field(e, "details")
      if details != none { details }
    }
  })
}

// ---------- habilidades ----------
#let skill-lines = {
  let lines = ()
  let flat = ()
  for s in (if type(get(data, "skills")) == array { get(data, "skills") } else { () }) {
    if type(s) == dictionary {
      let items = strs(get(s, "items"))
      if items.len() > 0 {
        let cat = field(s, "category")
        lines.push(if cat != none { cat + ": " + items.join(", ") } else { items.join(", ") })
      }
    } else if clean(s) != none { flat.push(clean(s)) }
  }
  if flat.len() > 0 { lines.insert(0, flat.join(", ")) }
  lines
}
#if skill-lines.len() > 0 { section(titles.skills, skill-lines.join(linebreak())) }

// ---------- certificações ----------
#let certs = dicts(get(data, "certifications")).filter(c => field(c, "name") != none)
#if certs.len() > 0 {
  section(titles.certifications, list(..certs.map(c =>
    join((field(c, "name"), field(c, "issuer"), field(c, "date")), ", "))))
}

// ---------- idiomas ----------
#let langs = dicts(get(data, "languages")).filter(l => field(l, "name") != none)
#if langs.len() > 0 {
  section(titles.languages, list(..langs.map(l =>
    join((field(l, "name"), field(l, "level")), " – "))))
}
