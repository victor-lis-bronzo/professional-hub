// Confere o PDF que o navegador compilou, como um programa de triagem o leria
// (BR-018, BR-029). Carregado só quando há currículo para conferir.
import { getDocument, GlobalWorkerOptions } from 'pdfjs-dist/legacy/build/pdf.mjs'
import worker from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'

GlobalWorkerOptions.workerSrc = worker

export type FileCheck = { ok: boolean; detail: string }
export type FileReview = { text: FileCheck; page: FileCheck; contact: FileCheck }

// sem espaços nem hífens: a quebra de linha do PDF não conta como diferença
const squash = (s: string) => s.normalize('NFKC').toLowerCase().replace(/[\s\u00ad\u2010-\u2015-]+/g, '')
const linkText = (s: string) => s.replace(/^https?:\/\/(www\.)?/, '').replace(/\/+$/, '')

// mesmo critério de vazio do modelo do currículo
function clean(v: unknown): string {
  if (typeof v === 'number') return String(v)
  if (typeof v !== 'string') return ''
  const t = v.replace(/\s+/g, ' ').trim()
  return ['', 'n/a', '-', 'null'].includes(t.toLowerCase()) ? '' : t
}
type Obj = Record<string, unknown>
const list = (v: unknown): Obj[] => Array.isArray(v) ? v.filter((x): x is Obj => !!x && typeof x === 'object' && !Array.isArray(x)) : []
const strings = (v: unknown) => Array.isArray(v) ? v.map(clean).filter(Boolean) : []

export async function extractText(pdf: Uint8Array): Promise<string> {
  // o pdf.js toma posse do buffer: vai uma cópia
  const task = getDocument({ data: pdf.slice() })
  try {
    const doc = await task.promise
    let text = ''
    for (let n = 1; n <= doc.numPages; n++) {
      const content = await (await doc.getPage(n)).getTextContent()
      for (const item of content.items) if ('str' in item) text += item.str + (item.hasEOL ? '\n' : ' ')
    }
    return text
  } finally { await task.destroy() }
}

// O que o modelo desenha, na ordem em que desenha.
function expected(cv: Obj): string[] {
  const out = [clean(cv.name), clean(cv.summary)]
  for (const e of list(cv.experience)) if (clean(e.role) || clean(e.company)) out.push(clean(e.role) || clean(e.company), ...strings(e.bullets))
  for (const p of list(cv.projects)) if (clean(p.name)) out.push(clean(p.name), clean(p.description), ...strings(p.bullets))
  for (const e of list(cv.education)) if (clean(e.institution) || clean(e.degree)) out.push(clean(e.institution) || clean(e.degree), clean(e.details))
  for (const s of Array.isArray(cv.skills) ? cv.skills : []) out.push(...(s && typeof s === 'object' ? strings((s as Obj).items) : [clean(s)]))
  for (const c of list(cv.certifications)) out.push(clean(c.name))
  for (const l of list(cv.languages)) out.push(clean(l.name))
  return out.filter(Boolean)
}

const short = (s: string) => s.length > 60 ? s.slice(0, 57) + '…' : s

export async function checkFile(pdf: Uint8Array, pages: number, data: unknown): Promise<FileReview> {
  const cv = (data ?? {}) as Obj
  const text = squash(await extractText(pdf))

  // cada trecho precisa aparecer depois do anterior: nada cortado nem fora de ordem
  let at = 0, missing = '', moved = ''
  for (const part of expected(cv)) {
    const needle = squash(part)
    const found = text.indexOf(needle, at)
    if (found >= 0) at = found + needle.length
    else if (text.includes(needle)) moved ||= part
    else missing ||= part
  }
  const contact = [clean(cv.name), clean(cv.email), clean(cv.phone), clean(cv.location), ...list(cv.links).map((l) => linkText(clean(l.url)))].filter(Boolean)
  const lost = contact.filter((c) => !text.includes(squash(c)))

  return {
    text: missing ? { ok: false, detail: `Este trecho não saiu legível no PDF: “${short(missing)}”.` }
      : moved ? { ok: false, detail: `Este trecho saiu fora de ordem no PDF: “${short(moved)}”.` }
      : { ok: true, detail: 'Nada cortado nem embaralhado no PDF.' },
    page: pages <= 1 ? { ok: true, detail: 'Cabe em uma página.' }
      : { ok: false, detail: `O currículo tem ${pages} páginas mesmo com a compactação máxima. Reduza o conteúdo.` },
    contact: lost.length ? { ok: false, detail: `Não saiu legível no PDF: ${lost.join(', ')}.` }
      : { ok: true, detail: clean(cv.phone) ? 'Nome, e-mail, telefone e links saem legíveis.' : 'Nome, e-mail e links saem legíveis. O currículo não tem telefone.' },
  }
}
