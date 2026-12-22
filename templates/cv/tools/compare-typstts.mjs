// Compila as fixtures do template com o typst.ts (WASM) fixado e grava os PDFs
// em um diretório de saída, para comparar o texto com o CLI do Typst:
//
//   mkdir /tmp/tts && cd /tmp/tts && npm init -y
//   npm i @myriaddreamin/typst.ts@0.7.0 @myriaddreamin/typst-ts-web-compiler@0.7.0
//   node <repo>/templates/cv/tools/compare-typstts.mjs <repo>/templates/cv/v1 /tmp/tts/out
//   for f in completo minimo patologico; do
//     diff <(pdftotext -layout /tmp/tts/out/$f.pdf -) <(<CLI do Typst> ... | pdftotext -layout - -)
//   done
//
// As fontes de texto vêm dos assets do typst.ts (CDN), as mesmas Libertinus do CLI.
import { createTypstCompiler, loadFonts } from '@myriaddreamin/typst.ts';
import fs from 'fs';
import path from 'path';

const [dir, out] = process.argv.slice(2);
fs.mkdirSync(out, { recursive: true });
const wasm = fs.readFileSync('node_modules/@myriaddreamin/typst-ts-web-compiler/pkg/typst_ts_web_compiler_bg.wasm');
const main = fs.readFileSync(path.join(dir, 'cv.typ'), 'utf8');
for (const f of ['completo', 'minimo', 'patologico']) {
  const c = createTypstCompiler();
  await c.init({ getModule: () => wasm, beforeBuild: [loadFonts([], { assets: ['text'] })] });
  c.addSource('/main.typ', main);
  c.mapShadow('/data.json', fs.readFileSync(path.join(dir, 'fixtures', f + '.json')));
  const r = await c.compile({ mainFilePath: '/main.typ', format: 1 }); // 1 = pdf
  if (!r.result) throw new Error(f + ': ' + JSON.stringify(r.diagnostics));
  fs.writeFileSync(path.join(out, f + '.pdf'), r.result);
  console.log(f, 'ok');
}
