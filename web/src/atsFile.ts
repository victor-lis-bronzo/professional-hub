// Extrai o texto do PDF que o navegador compilou, como um programa de triagem o leria
// (BR-018, BR-029). Quem confere e dá a nota é o hub (internal/cv). Carregado só
// quando há currículo para conferir.
import { getDocument, GlobalWorkerOptions } from 'pdfjs-dist/legacy/build/pdf.mjs'
import worker from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'

GlobalWorkerOptions.workerSrc = worker

export async function extractText(pdf: Uint8Array): Promise<string> {
  // o pdf.js toma posse do buffer: vai uma cópia
  const task = getDocument({ data: pdf.slice() })
  try {
    const doc = await task.promise
    let text = ''
    for (let n = 1; n <= doc.numPages; n++) {
      // sem normalizar: o hub compara com o que está escrito no currículo
      const content = await (await doc.getPage(n)).getTextContent({ disableNormalization: true })
      // o pdf.js já devolve os espaços como itens
      for (const item of content.items) if ('str' in item) text += item.str + (item.hasEOL ? '\n' : '')
      text += '\n'
    }
    return text
  } finally { await task.destroy() }
}
