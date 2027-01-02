// O que um leitor pode usar, além do próprio JavaScript.
const semTags = (html) => String(html).replace(/<(style|script)[\s\S]*?<\/\1>/gi, ' ').replace(/<[^>]+>/g, ' ')
  .replace(/&nbsp;/g, ' ').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, '&')
  .replace(/\s+/g, ' ').trim()
// Um pedaço para cada tag de abertura que tem a marca, até a próxima.
function blocos(html, marca) {
  const inicios = [...String(html).matchAll(/<[a-z][^>]*>/gi)].filter((m) => m[0].includes(marca)).map((m) => m.index)
  return inicios.map((i, n) => html.slice(i, inicios[n + 1]))
}
// O texto da primeira tag que tem a marca, até ela fechar.
function texto(bloco, marca) {
  const m = [...bloco.matchAll(/<([a-z][a-z0-9]*)[^>]*>/gi)].find((t) => t[0].includes(marca))
  if (!m) return ''
  const resto = bloco.slice(m.index + m[0].length)
  const fim = resto.toLowerCase().indexOf('</' + m[1].toLowerCase())
  return semTags(fim < 0 ? resto : resto.slice(0, fim))
}
// O primeiro href que tem o trecho, sem nada depois de "?" ou "#".
function link(bloco, trecho) {
  const m = [...bloco.matchAll(/href\s*=\s*["']([^"']+)["']/gi)].map((h) => h[1].replace(/&amp;/g, '&')).find((h) => h.includes(trecho))
  return m ? m.split(/[?#]/)[0] : ''
}

// Trava o que é de todos os leitores, antes do primeiro: ele não atribui, mas
// "[1].forEach([].push, JSON)" escreve mesmo assim. E "[].map.constructor('…')()" criaria código novo.
function protege() {
  Object.defineProperty(Function.prototype, 'constructor', { value: undefined, writable: false, configurable: false })
  const vistos = new Set()
  const trava = (o) => {
    if (o === null || (typeof o !== 'object' && typeof o !== 'function') || vistos.has(o)) return
    vistos.add(o)
    Object.freeze(o)
    trava(Object.getPrototypeOf(o))
    for (const nome of Reflect.ownKeys(o)) {
      const d = Object.getOwnPropertyDescriptor(o, nome)
      trava(d.value)
      trava(d.get)
      trava(d.set)
    }
  }
  const pares = [].values()
  ;[blocos, texto, link, semTags, String, Number, Array, Math, JSON, RegExp, Set, Map, Date, parseInt, parseFloat, isNaN, Promise,
    pares, pares.map && pares.map(String), new Set().values(), new Map().values(), ''.matchAll(/a/g), ''[Symbol.iterator]()].forEach(trava)
}

// O leitor de um alerta não para os outros.
function le(alerta, email) {
  try {
    /^/.test('') // apaga RegExp.input e RegExp.$1, que guardam o texto lido pelo leitor anterior
    const vagas = alerta.ler(Object.freeze(email))
    if (vagas === null) return { outcome: 'sem_vagas', jobs: [], error: '' }
    if (!Array.isArray(vagas) || !vagas.length) return { outcome: 'nao_leu', jobs: [], error: 'nenhuma vaga encontrada' }
    const grande = { outcome: 'nao_leu', jobs: [], error: 'resultado grande demais' }
    if (vagas.length > 50) return grande
    const jobs = vagas.map(vaga) // mede o que vai ser enviado, depois de virar texto
    if (JSON.stringify(jobs).length > 200000) return grande
    return { outcome: 'com_vagas', jobs, error: '' }
  } catch (e) {
    let error = 'erro sem mensagem'
    try { error = String(e && e.message).slice(0, 200) } catch {}
    return { outcome: 'nao_leu', jobs: [], error }
  }
}

const campo = (v) => (v === undefined || v === null ? '' : String(v).replace(/\s+/g, ' ').trim())
function vaga(v) {
  return {
    title: campo(v.titulo), company: campo(v.empresa), url: campo(v.link), location: campo(v.local),
    work_mode: campo(v.modalidade), contract: campo(v.contrato), salary: campo(v.salario), published_at: campo(v.publicada_em),
  }
}
