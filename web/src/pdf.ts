// Compila o PDF do currículo no navegador. O servidor só compila quando um agente
// pede para ver (internal/render) e não guarda o PDF.
// typst.ts em versão fixa (package.json), compilador WASM e fontes servidos pelo
// próprio hub, sem CDN. Carregado só quando o usuário pede o PDF.
import wasmUrl from '@myriaddreamin/typst-ts-web-compiler/pkg/typst_ts_web_compiler_bg.wasm?url'
import regular from '@expo-google-fonts/libertinus-serif/400Regular/LibertinusSerif_400Regular.ttf?url'
import italic from '@expo-google-fonts/libertinus-serif/400Regular_Italic/LibertinusSerif_400Regular_Italic.ttf?url'
import bold from '@expo-google-fonts/libertinus-serif/700Bold/LibertinusSerif_700Bold.ttf?url'
import boldItalic from '@expo-google-fonts/libertinus-serif/700Bold_Italic/LibertinusSerif_700Bold_Italic.ttf?url'

const bytes = (url: string) => fetch(url).then((r) => {
  if (!r.ok) throw new Error(`não foi possível carregar ${url}`)
  return r.arrayBuffer()
})

// Passos de compactação do template (campo interno `_fit`, de 0 a MAX_FIT): fonte
// 10,5 → 10 → 9,5 pt, margens e espaçamentos menores. 3 é o piso legível.
export const MAX_FIT = 3

export type Stage = 'baixando' | 'compilando'
export type Compiled = { pdf: Uint8Array; pages: number; fit: number }

// Conta as páginas pela árvore do PDF.
export function countPages(pdf: Uint8Array): number {
  const text = new TextDecoder('latin1').decode(pdf)
  const leaves = text.match(/\/Type\s*\/Page(?![\w])/g)
  if (leaves) return leaves.length
  const count = text.match(/\/Type\s*\/Pages[^>]*?\/Count\s+(\d+)/)
  return count ? Number(count[1]) : 1
}

// Compila o currículo e tenta caber em 1 página: repete com o próximo passo de
// compactação até caber ou chegar ao piso. Se no piso ainda passa de 1 página,
// devolve o resultado do piso com `pages > 1` para a interface avisar.
export async function compileCV(source: string, data: unknown, onStage?: (s: Stage) => void): Promise<Compiled> {
  onStage?.('baixando')
  const { createTypstCompiler, loadFonts } = await import('@myriaddreamin/typst.ts')
  const [wasm, ...fonts] = await Promise.all([wasmUrl, regular, italic, bold, boldItalic].map(bytes))
  onStage?.('compilando')
  const compiler = createTypstCompiler()
  await compiler.init({
    getModule: () => wasm,
    beforeBuild: [loadFonts(fonts.map((f) => new Uint8Array(f)), { assets: false })],
  })
  compiler.addSource('/main.typ', source)
  let last: Compiled = { pdf: new Uint8Array(), pages: 0, fit: 0 }
  for (let fit = 0; fit <= MAX_FIT; fit++) {
    compiler.mapShadow('/data.json', new TextEncoder().encode(JSON.stringify({ ...(data as object), _fit: fit })))
    const out = await compiler.compile({ mainFilePath: '/main.typ', format: 1 }) // 1 = PDF
    if (!out.result) {
      const msg = (out.diagnostics ?? []).map((d) => (typeof d === 'string' ? d : d.message)).join('; ')
      throw new Error('falha ao compilar o currículo: ' + (msg || 'erro desconhecido'))
    }
    last = { pdf: out.result, pages: countPages(out.result), fit }
    if (last.pages <= 1) break
  }
  return last
}
