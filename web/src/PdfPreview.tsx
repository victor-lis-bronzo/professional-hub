// O Chrome do Android não mostra PDF dentro da página (o quadro fica vazio ou só
// oferece abrir). Lá, em vez do quadro, um botão abre o PDF fora do hub.
const canEmbed = navigator.pdfViewerEnabled !== false && !/Android/i.test(navigator.userAgent)

export function PdfPreview({ url, pages }: { url: string; pages: number }) {
  if (canEmbed) return <iframe className="pdf" title="Pré-visualização do currículo" src={url + '#toolbar=0'} />
  return (
    <div role="status" className="pdf-ready">
      <b>PDF pronto</b> <small>{pages} {pages === 1 ? 'página' : 'páginas'}</small>
      <p className="help">Este navegador não mostra PDF dentro da página. Abra em outra aba ou baixe para ver no leitor do aparelho.</p>
      <a className="btn" href={url} target="_blank" rel="noopener">Abrir PDF</a>
    </div>
  )
}
