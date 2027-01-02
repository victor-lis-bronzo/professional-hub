// A regra das datas e horas da busca do hub, em um lugar só: a próxima busca, a nova tentativa e
// "antes do amanhecer", a partir dos horários escolhidos (BR-058). Sem imports: a conferência
// checks/horarios.mjs a carrega direto no Node.

// GET e PUT /api/search-times.
export type SearchTimes = { times: string[]; next_at: string; due_at?: string; next_retry_at?: string }

const HOUR = 3600000
const DAY = 24 * HOUR
const OFFSET = 3 * HOUR // São Paulo é UTC-3, sem horário de verão
const dayOf = (t: number) => Math.floor((t - OFFSET) / DAY)
const hourOf = (t: number) => Math.floor((t - OFFSET) / HOUR) % 24

// As horas escolhidas, em ordem; sem a resposta do hub, as de quem nunca escolheu: 6h.
export const hoursOf = (times?: SearchTimes | null) => times?.times?.length ? times.times.map((t) => Number(t.slice(0, 2))) : [6]

// "às 6h", "à meia-noite", "à 1h".
export const atHour = (h: number) => h === 0 ? 'à meia-noite' : h === 1 ? 'à 1h' : `às ${h}h`
export const everyDay = (hours: number[]) => hours.map(atHour).join(' e ')

// Os horários de ontem a depois de amanhã, em ordem.
const slots = (now: number, hours: number[]) => [-1, 0, 1, 2].flatMap((d) => hours.map((h) => (dayOf(now) + d) * DAY + h * HOUR + OFFSET))
export const lastSlot = (now: number, hours: number[]) => slots(now, hours).filter((t) => t <= now).at(-1)!
export const nextSlot = (now: number, hours: number[]) => slots(now, hours).find((t) => t > now)!

// O dia do hub começa no primeiro horário escolhido; antes dele, ainda é o de ontem.
export const dayStart = (now: number, hours: number[]) => lastSlot(now, hours.slice(0, 1))
export const beforeDawn = (now: number, hours: number[]) => dayOf(dayStart(now, hours)) < dayOf(now)

// A meia-noite que vem é o fim de hoje.
const today = (slot: number, now: number) => dayOf(slot) === dayOf(now) || hourOf(slot) === 0 && slot - now <= DAY
const morning = (h: number) => h >= 5 && h < 12

function phrase(slot: number, now: number) {
  const h = hourOf(slot)
  if (h === 0) return atHour(h)
  if (morning(h)) return `${today(slot, now) ? 'hoje' : 'amanhã'} cedo`
  return today(slot, now) ? atHour(h) : `amanhã ${atHour(h)}`
}

// "A próxima busca será <isto>."
export function willBe(now: number, hours: number[]) {
  const slot = nextSlot(now, hours)
  return `${today(slot, now) ? 'hoje' : 'amanhã'}, ${atHour(hourOf(slot))}`
}

// "<isto> o hub procura de novo" (ou "vai tentar de novo <isto>"), dada a hora da última leitura,
// que falhou ou não. É a única regra da próxima leitura; a tabela de casos está em
// checks/horarios.mjs. Vazio, sem os horários do hub: a tela não promete.
export function nextRead(last: number, failed: boolean, times: SearchTimes | null | undefined, now = Date.now()) {
  if (!times?.times?.length) return ''
  const pending = Date.parse(times.next_retry_at ?? '')
  if (failed && pending > now) return atHour(hourOf(pending))
  const hours = hoursOf(times)
  // A busca devida: só o hub sabe se um horário já valia quando passou (BR-058/E3). O que chegou
  // depois de ele responder, já valia.
  const due = Date.parse(times.next_at) <= now ? lastSlot(now, hours) : Date.parse(times.due_at ?? '')
  // devida e ainda não lida, ou a nova tentativa, uma hora depois, ainda não rodou (sem busca
  // devida, `due` é NaN e nada disto vale)
  if (last < due || failed && last < due + HOUR && now >= due + HOUR) return 'daqui a pouco'
  const next = nextSlot(now, hours)
  if (failed && beforeDawn(now, hours)) return atHour(hourOf(next))
  const said = phrase(next, now)
  // a nova tentativa de hoje é dita pela hora: "cedo" é só a de amanhã
  return failed && said === 'hoje cedo' ? atHour(hourOf(next)) : said
}
