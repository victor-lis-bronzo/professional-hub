// O texto que se espera ler no PDF, sem depender do leitor de PDF (testável no Node).
// sem espaços nem hífens: a quebra de linha do PDF não conta como diferença
export const squash = (s: string) => s.normalize('NFKC').toLowerCase().replace(/[\s\p{Cf}\u2010-\u2015-]+/gu, '')
export const linkText = (s: string) => s.replace(/^https?:\/\/(www\.)?/, '').replace(/\/+$/, '')

// mesmo critério de vazio do modelo do currículo
export function clean(v: unknown): string {
  if (typeof v === 'number') return String(v)
  if (typeof v !== 'string') return ''
  const t = v.replace(/\s+/g, ' ').trim()
  return ['', 'n/a', '-', 'null'].includes(t.toLowerCase()) ? '' : t
}
export type Obj = Record<string, unknown>
export const list = (v: unknown): Obj[] => Array.isArray(v) ? v.filter((x): x is Obj => !!x && typeof x === 'object' && !Array.isArray(x)) : []
const strings = (v: unknown) => Array.isArray(v) ? v.map(clean).filter(Boolean) : []

// O que o modelo desenha, na ordem em que desenha.
export function expected(cv: Obj): string[] {
  const out = [clean(cv.name), clean(cv.summary)]
  for (const e of list(cv.experience)) if (clean(e.role) || clean(e.company)) out.push(clean(e.role) || clean(e.company), ...strings(e.bullets))
  for (const p of list(cv.projects)) if (clean(p.name)) out.push(clean(p.name), clean(p.description), ...strings(p.bullets))
  for (const e of list(cv.education)) if (clean(e.institution) || clean(e.degree)) out.push(clean(e.institution) || clean(e.degree), clean(e.details))
  // o modelo imprime primeiro as habilidades soltas, juntas, e depois as categorias
  const skills: unknown[] = Array.isArray(cv.skills) ? cv.skills : []
  const grouped = (s: unknown) => !!s && typeof s === 'object' && !Array.isArray(s)
  out.push(...skills.filter((s) => !grouped(s)).map(clean))
  for (const s of skills.filter(grouped)) out.push(...strings((s as Obj).items))
  for (const c of list(cv.certifications)) out.push(clean(c.name))
  for (const l of list(cv.languages)) out.push(clean(l.name))
  return out.filter(Boolean)
}
