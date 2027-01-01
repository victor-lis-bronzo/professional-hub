// Fila e detalhe da vaga lendo notas da empresa, histórico e exceções.
// Dados inventados: Empresa Aurora, Instituto Modelo, example.com.
import { withPage } from './pagina.mjs'

const now = '2026-12-30T12:00:00Z'
const companyAurora = {
  id: 'c-aurora',
  name: 'Empresa Aurora',
  ratings: {
    horario: { id: 'r1', company_id: 'c-aurora', kind: 'horario', score: 8, note: 'Cobrança só no prazo combinado.', origin: 'agente', scope: 'geral', created_at: '2026-12-14T12:00:00Z' },
    beneficios: { id: 'r2', company_id: 'c-aurora', kind: 'beneficios', score: 9, note: 'Saúde, alimentação e auxílio remoto.', origin: 'usuario', scope: 'geral', created_at: '2026-12-02T12:00:00Z' },
    qualidade: { id: 'r3', company_id: 'c-aurora', kind: 'qualidade', score: 7, note: 'Mais elogios que queixas.', origin: 'agente', scope: 'ti', created_at: '2026-12-14T12:00:00Z' },
  },
  applications: [
    { id: 'a1', job_id: 'old1', job_title: 'Dev', company_name: 'Empresa Aurora', status: 'sem_resposta', sent_at: '2026-08-12T12:00:00Z', created_at: '2026-08-12T12:00:00Z', updated_at: '2026-08-12T12:00:00Z', cv_filename: 'cv.pdf', cv_template_version: '1', cv_compiler_version: '1' },
    { id: 'a2', job_id: 'old2', job_title: 'Dev', company_name: 'Empresa Aurora', status: 'encerrada', sent_at: '2026-11-03T12:00:00Z', created_at: '2026-11-03T12:00:00Z', updated_at: '2026-11-03T12:00:00Z', cv_filename: 'cv.pdf', cv_template_version: '1', cv_compiler_version: '1' },
  ],
  rating_history: [],
  jobs: [],
  created_at: now,
  updated_at: now,
}

const companyModelo = {
  id: 'c-modelo',
  name: 'Instituto Modelo',
  ratings: {
    horario: { id: 'r4', company_id: 'c-modelo', kind: 'horario', score: 6, note: 'Alguns relatos de plantão.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
    beneficios: { id: 'r5', company_id: 'c-modelo', kind: 'beneficios', score: 8, note: 'Saúde e alimentação.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
    qualidade: { id: 'r6', company_id: 'c-modelo', kind: 'qualidade', score: 8, note: 'Mais elogios que queixas.', origin: 'agente', scope: 'geral', created_at: '2026-12-10T12:00:00Z' },
  },
  applications: [],
  rating_history: [],
  jobs: [],
  created_at: now,
  updated_at: now,
}

const companies = { 'c-aurora': companyAurora, 'c-modelo': companyModelo }

const jobAurora = {
  id: 'v-aurora',
  company_id: 'c-aurora',
  company_name: 'Empresa Aurora',
  title: 'Desenvolvedora React Júnior',
  url: 'https://example.com/aurora',
  location: 'Remoto',
  compat_score: 9,
  compat_note: 'React e TypeScript.',
  compat_origin: 'agente',
  past_attempts: 2,
  origin: 'agente',
  status: 'para_revisar',
  created_at: now,
  fit: {
    group: 'primeiro',
    size_name: 'Grande',
    points: [
      { key: 'horario', score: 8, min: 7, source: 'empresa', scope: 'geral', rated_at: '2026-12-14T12:00:00Z' },
      { key: 'beneficios', score: 9, min: 7, source: 'empresa', scope: 'geral', rated_at: '2026-12-02T12:00:00Z' },
      { key: 'qualidade', score: 7, min: 7, source: 'empresa', scope: 'ti', rated_at: '2026-12-14T12:00:00Z' },
    ],
  },
}

const jobModeloBase = {
  id: 'v-modelo',
  company_id: 'c-modelo',
  company_name: 'Instituto Modelo',
  title: 'Engenheira de Software Júnior',
  url: 'https://example.com/modelo',
  location: 'Remoto',
  compat_score: 8,
  compat_note: 'Stack compatível.',
  compat_origin: 'agente',
  hours_score: 8,
  hours_note: 'O time desta vaga não faz plantão.',
  hours_origin: 'usuario',
  past_attempts: 0,
  origin: 'agente',
  status: 'para_revisar',
  created_at: now,
  fit: {
    group: 'primeiro',
    size_name: 'Grande',
    points: [
      { key: 'horario', score: 8, min: 7, source: 'vaga' },
      { key: 'beneficios', score: 8, min: 7, source: 'empresa', scope: 'geral', rated_at: '2026-12-10T12:00:00Z' },
      { key: 'qualidade', score: 8, min: 7, source: 'empresa', scope: 'geral', rated_at: '2026-12-10T12:00:00Z' },
    ],
  },
}

let jobModelo = structuredClone(jobModeloBase)
const deletedRatings = []

const entryAurora = {
  group: 'primeiro',
  size_name: 'Grande',
  must: ['Júnior, CLT e remoto'],
  compat: 9,
  at: '2026-12-20T12:00:00Z',
  points: [
    { key: 'horario', score: 7, min: 5 },
    { key: 'beneficios', score: 8, min: 5 },
    { key: 'qualidade', score: 6, min: 5 },
  ],
}

async function api(req, url, send) {
  if (url.pathname === '/api/companies') {
    return send(200, { companies: [companyAurora, companyModelo] })
  }
  const compMatch = url.pathname.match(/^\/api\/companies\/([\w-]+)$/)
  if (compMatch && companies[compMatch[1]]) {
    return send(200, companies[compMatch[1]])
  }
  const delRating = url.pathname.match(/^\/api\/jobs\/([\w-]+)\/ratings\/(\w+)$/)
  if (req.method === 'DELETE' && delRating && delRating[1] === 'v-modelo') {
    deletedRatings.push(delRating[2])
    jobModelo = {
      ...jobModelo,
      hours_score: undefined,
      hours_note: undefined,
      hours_origin: undefined,
      fit: {
        ...jobModelo.fit,
        points: jobModelo.fit.points.map((p) =>
          p.key === delRating[2] ? { key: 'horario', score: 6, min: 7, source: 'empresa', scope: 'geral', rated_at: '2026-12-10T12:00:00Z' } : p,
        ),
      },
    }
    return send(200, jobModelo)
  }
  if (url.pathname === '/api/jobs/v-aurora') {
    const facts = { work_mode: { value: 'remoto' }, contract: { value: 'clt' }, level: { value: 'junior' } }
    return send(200, { job: jobAurora, entry: entryAurora, company: companyAurora, events: [], facts })
  }
  if (url.pathname === '/api/jobs/v-modelo') {
    return send(200, { job: jobModelo, company: companyModelo, events: [] })
  }
  if (url.pathname === '/api/jobs') {
    const status = url.searchParams.get('status')
    if (status === 'para_revisar') return send(200, { jobs: [jobAurora, jobModelo] })
    return send(200, { jobs: [] })
  }
  return send(200, {})
}

await withPage(api, async ({ run, until, button, open, check }) => {
  await open('#/vagas/v-aurora')
  await until(`!!document.querySelector('.company') && document.querySelector('.title h1')?.innerText === 'Desenvolvedora React Júnior' && document.querySelectorAll('.queue .row').length === 2`)

  const groupTitles = await run(`[...document.querySelectorAll('.group h2')].map((h) => h.innerText)`)
  check(groupTitles[0] === 'Grande, 2' && !groupTitles.some((g) => g.includes('alvo')), 'fila não separa empresas-alvo', JSON.stringify(groupTitles))

  const rowChecks = await run(`[...document.querySelectorAll('.row')].map((r) => ({ me: r.querySelector('.me')?.innerText ?? '', need: r.querySelector('.need')?.innerText ?? '' }))`)
  check(rowChecks[0].me.includes('Você já tentou aqui 2 vezes') && !rowChecks[0].need, 'tentativas anteriores aparecem em cor secundária (.me)', JSON.stringify(rowChecks[0]))
  check(rowChecks[1].me.includes('Exceção nesta vaga: horário 8') && !rowChecks[1].need, 'exceção na vaga aparece em cor secundária (.me)', JSON.stringify(rowChecks[1]))

  const headerLine = await run(`document.querySelector('.title > p')?.innerText ?? ''`)
  const factsText = await run(`document.querySelector('.facts2')?.innerText ?? ''`)
  check(headerLine.startsWith('Empresa Aurora. Chegou') && ['Modalidade', 'Contrato', 'Nível', 'CLT'].every((x) => factsText.includes(x)), 'cabeçalho mostra a empresa e quando chegou; "A vaga", modalidade, contrato e nível', headerLine + ' | ' + factsText)

  const noteText = await run(`document.querySelector('.note')?.innerText ?? ''`)
  check(noteText.includes('Você já tentou aqui 2 vezes') && noteText.includes('12/08') && noteText.includes('03/11'), 'aviso de tentativas anteriores aparece acima do cartão da empresa', noteText)

  const links = await run(`[...document.querySelectorAll('.links-row > *')].map((el) => el.innerText.trim())`)
  check(['Abrir a empresa', 'Ver de onde vieram as notas'].every((x) => links.includes(x)), 'bloco "A empresa" tem os links para a empresa e a origem das notas', JSON.stringify(links))
  const menu = async (item) => {
    await run(`document.querySelector('.dhead .menu > button').click()`)
    await until(`!!document.querySelector('.menu button')`)
    await run(`[...document.querySelectorAll('.menu button')].find((b) => b.innerText.trim() === '${item}').click()`)
  }
  await run(`${button('Ver de onde vieram as notas')}.click()`)
  await until(`document.querySelector('.company').innerText.includes('Geral · 14/12')`)

  const cardAurora = await run(`document.querySelector('.company').innerText`)
  check(cardAurora.includes('Geral · 14/12') && cardAurora.includes('Corrigida por você · 02/12') && cardAurora.includes('Setor de TI · 14/12'), 'cartão exibe escopo, origem e data das notas da empresa', cardAurora)

  await menu('Por que entrou?')
  await until(`!!document.querySelector('.why-in')`)
  const whyText = await run(`document.querySelector('.why-in').innerText`)
  check(whyText.includes('Horário 7, benefícios 8 e reputação 6. Mínimo 5 em cada ponto.'), 'Por que entrou? continua mostrando os valores do dia de entrada', whyText)

  // Exceção na vaga
  await open('#/vagas/v-modelo')
  await until(`document.querySelector('.title h1')?.innerText === 'Engenheira de Software Júnior' && document.querySelector('.company').innerText.includes('Na empresa: 6')`)

  const cardModelo = await run(`document.querySelector('.company').innerText`)
  check(cardModelo.includes('8') && cardModelo.includes('O time desta vaga não faz plantão.') && cardModelo.includes('Só nesta vaga. Na empresa: 6'), 'exceção e nota da empresa aparecem juntas', cardModelo)

  await run(`${button('Voltar à nota da empresa')}.click()`)
  await until(`!document.querySelector('.company').innerText.includes('Só nesta vaga.')`)
  check(deletedRatings.length === 1 && deletedRatings[0] === 'horario', 'Voltar à nota da empresa apaga a exceção na vaga', JSON.stringify(deletedRatings))
})
