// Confere o PDF que o navegador compilou, como um programa de triagem o leria
// (BR-018, BR-029). Carregado só quando há currículo para conferir.
import { getDocument, GlobalWorkerOptions } from 'pdfjs-dist/legacy/build/pdf.mjs'
import worker from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'
import { clean, expected, linkText, list, squash, type Obj } from './atsText.ts'

GlobalWorkerOptions.workerSrc = worker

export type FileCheck = { ok: boolean; detail: string }
export type FileReview = { text: FileCheck; page: FileCheck; contact: FileCheck }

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
