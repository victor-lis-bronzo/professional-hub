// Compila o PDF do currículo no navegador (o servidor não compila nem guarda PDF).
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

export async function compileCV(source: string, data: unknown): Promise<Uint8Array> {
  const { createTypstCompiler, loadFonts } = await import('@myriaddreamin/typst.ts')
  const [wasm, ...fonts] = await Promise.all([wasmUrl, regular, italic, bold, boldItalic].map(bytes))
  const compiler = createTypstCompiler()
  await compiler.init({
    getModule: () => wasm,
    beforeBuild: [loadFonts(fonts.map((f) => new Uint8Array(f)), { assets: false })],
  })
  compiler.addSource('/main.typ', source)
  compiler.mapShadow('/data.json', new TextEncoder().encode(JSON.stringify(data)))
  const out = await compiler.compile({ mainFilePath: '/main.typ', format: 1 }) // 1 = PDF
  if (!out.result) {
    const msg = (out.diagnostics ?? []).map((d) => (typeof d === 'string' ? d : d.message)).join('; ')
    throw new Error('falha ao compilar o currículo: ' + (msg || 'erro desconhecido'))
  }
  return out.result
}
