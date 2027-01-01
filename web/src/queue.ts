import type { CollectedJob, FoundJob, Job } from './api'

// "Para decidir" (tela-para-decidir): em que grupo cai cada vaga e o que entra no número da aba.
// A mesma conta vale na lista, no topo e na outra aba.
// A barrada no registro (`found`) não sai do grupo porque a nota mudou: sai quando o usuário libera
// ou descarta, ou quando o agente a registra de novo e ela passa.
export type Item = Job & { found?: boolean; facts?: FoundJob['facts']; reason?: string }
export type ReviewItem = FoundJob & { fit: NonNullable<Job['fit']> }
export const isBlocked = (j: Item) => !j.discard_suggested_reason && (!!j.found || j.fit?.group === 'abaixo')

// A vaga barrada no registro, no formato da lista e da página.
export const asItem = (f: ReviewItem): Item => ({ ...f, found: true, origin: 'agente', status: f.state === 'dispensada' ? 'descartada' : 'para_revisar' } as Item)

export function split(review: Job[], suggested: Job[]) {
  const open = review.filter((j) => !j.discard_suggested_reason)
  return { open: open.filter((j) => !isBlocked(j)), blocked: open.filter(isBlocked), suggested }
}

export const toDecide = (review: Job[], suggested: Job[]) => split(review, suggested).open.length + suggested.length

// Maior nota primeiro; sem nota por último; empate, a mais nova.
export const byScore = (a: Job, b: Job) => (b.compat_score ?? -1) - (a.compat_score ?? -1) || b.created_at.localeCompare(a.created_at)

// Os grupos de quem espera decisão, na ordem da tela, sem os vazios. "Já tem currículo" vem
// primeiro; depois um grupo por tamanho de empresa (os que aparecem antes, depois os outros).
export function sections(open: Job[]) {
  const ready = open.filter((j) => j.pending_application)
  const rest = open.filter((j) => !j.pending_application)
  const sizeName = (j: Job) => j.fit?.group === 'primeiro' || j.fit?.group === 'depois' ? j.fit.size_name || 'Outro tamanho' : 'Vagas'
  const sized = rest.filter((j) => j.fit?.group !== 'confirmar')
  const rank = (name: string) => name === 'Outro tamanho' ? 2 : sized.some((j) => sizeName(j) === name && j.fit?.group === 'depois') ? 1 : 0
  const names = [...new Set(sized.map(sizeName))].sort((a, b) => rank(a) - rank(b) || a.localeCompare(b, 'pt-BR'))
  return [
    { title: 'Já tem currículo', jobs: ready },
    ...names.map((name) => ({ title: name, jobs: sized.filter((j) => sizeName(j) === name) })),
    { title: 'Falta saber algo', jobs: rest.filter((j) => j.fit?.group === 'confirmar') },
  ].filter((s) => s.jobs.length)
}

// O título da opinião do Claude, pela nota (sem arredondar: 7,9 ainda é "em parte").
export const opinionTitle = (score: number) => score >= 8 ? 'Combina com você' : score >= 6 ? 'Combina em parte' : 'Combina pouco'

// O número da aba "Novas" (tela-novas) conta só as que esperam o toque: interesse e título em
// dúvida têm o seu próprio grupo, e a que o Claude acha que não serve tem outra situação.
export const untouched = (j: CollectedJob) => j.state === 'nova' && !j.interest && !j.in_doubt
