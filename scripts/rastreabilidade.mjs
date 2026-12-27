// Confere que todo teste esperado da wiki está ligado a um teste de verdade.
//   node scripts/rastreabilidade.mjs            a tabela existe, está verde e o arquivo cita o id
//   node scripts/rastreabilidade.mjs saida.log  além disso, o teste rodou e passou (saída de `go test -v` ou `npm run check`)
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { basename, extname, join } from 'node:path'

process.chdir(new URL('..', import.meta.url).pathname)
const pages = readdirSync('wiki', { recursive: true }).filter((f) => f.endsWith('.md')).map((f) => {
  const text = readFileSync(join('wiki', f), 'utf8')
  return { slug: basename(f, '.md'), text, field: (k) => text.match(new RegExp(`^${k}: *"?([^"\\n]*)`, 'm'))?.[1].trim() }
})
const section = (text, title) => text.split(/^## /m).find((s) => s.startsWith(title + '\n')) ?? ''
const all = (text, re) => [...text.matchAll(re)].map((m) => m[1])

const declared = new Set()
for (const p of pages.filter((p) => !['draft', 'deprecated'].includes(p.field('status')))) {
  const id = p.field('id')
  if (p.field('type') === 'business-rule') for (const n of all(section(p.text, 'Exemplos'), /^### Exemplo (\d+)/gm)) declared.add(`${id}/E${n}`)
  if (p.field('type') === 'requirement') for (const n of all(section(p.text, 'Critérios de aceite'), /^### Critério (\d+)/gm)) declared.add(`${id}/C${n}`)
  if (['concept', 'entity', 'ui-spec'].includes(p.field('type'))) for (const n of all(section(p.text, 'Testes esperados'), /^- (T\d+):/gm)) declared.add(`${p.slug}/${n}`)
}

const log = process.argv[2] && readFileSync(process.argv[2], 'utf8')
const passed = log && log.split('\n').filter((l) => /^\s*--- PASS:|^ok /.test(l)).join('\n')
const kind = log && (/^\s*--- PASS:/m.test(log) ? '.go' : '.mjs')
const cites = (text, id) => new RegExp(`${id}(?!\\d)`).test(text)
const problems = [], listed = new Set()
let ran = 0
for (const p of pages.filter((p) => p.field('type') === 'task' && p.field('status') !== 'cancelled')) {
  for (const row of section(p.text, 'Rastreabilidade de testes').split('\n').filter((l) => l.startsWith('| `'))) {
    const [id, file, state, note] = row.split('|').slice(1).map((c) => c.replaceAll('`', '').trim())
    const bad = (why) => problems.push(`${id} (${p.slug}): ${why}`)
    listed.add(id)
    if (!declared.has(id)) bad('nenhuma página em vigor declara este teste')
    if (state === 'n/a') { if (!note) bad('n/a sem motivo'); continue }
    if (state !== 'green') { bad(`estado "${state}"`); continue }
    if (!existsSync(file)) { bad(`${file} não existe`); continue }
    if (!cites(readFileSync(file, 'utf8'), id)) bad(`${file} não tem teste com este id no nome`)
    if (extname(file) === kind) { ran++; if (!cites(passed, id)) bad('não rodou ou não passou') }
  }
}
for (const id of declared) if (!listed.has(id)) problems.push(`${id}: nenhuma tarefa liga este teste esperado a um arquivo`)
if (!declared.size || (log !== undefined && !ran)) problems.push('nada foi conferido: a wiki ou a saída dos testes mudou de formato')

for (const p of problems) console.log(`${process.env.CI ? '::error::' : 'FALHA '}${p}`)
console.log(`${declared.size} testes esperados, ${problems.length} problema(s)${log ? `, ${ran} linhas conferidas na saída` : ''}`)
process.exit(problems.length ? 1 : 0)
