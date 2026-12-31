// O Chrome do Android não mostra PDF dentro da página (o quadro fica vazio ou só
// oferece abrir). Lá o PDF só é baixado: não há prévia.
export const canEmbed = () => navigator.pdfViewerEnabled !== false && !/Android/i.test(navigator.userAgent)

export function PdfPreview({ url }: { url: string }) {
  return <iframe className="pdf" title="Pré-visualização do currículo" src={url + '#toolbar=0'} />
}
