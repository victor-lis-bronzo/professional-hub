// A regra dos horários nas telas (src/schedule.ts): a próxima busca, a nova tentativa e "antes do
// amanhecer", com o horário padrão, meia-noite, dois horários e de madrugada.
import * as s from '../src/schedule.ts'

let failures = 0
const is = (name, got, want) => {
  const ok = JSON.stringify(got) === JSON.stringify(want)
  if (!ok) failures++
  console.log(`${ok ? 'ok   ' : 'FALHA'} horários: ${name}${ok ? '' : `: ${JSON.stringify(got)}, quer ${JSON.stringify(want)}`}`)
}
// hora de São Paulo (UTC-3) no fim de 2026; `day` 32 é 1º de janeiro
const sp = (day, h, m = 0) => Date.UTC(2026, 11, day, h + 3, m)
const times = (list, retry) => ({ times: list.map((h) => `${String(h).padStart(2, '0')}:00`), next_at: '', ...(retry && { next_retry_at: new Date(retry).toISOString() }) })

is('as horas escolhidas', s.hoursOf(times([6, 18])), [6, 18])
is('sem os horários do hub, vale o de sempre', [s.hoursOf(null), s.hoursOf({})], [[6], [6]])
is('o cartão com um horário', s.everyDay([6]), 'às 6h')
is('o cartão com dois', s.everyDay([6, 18]), 'às 6h e às 18h')
is('meia-noite por extenso', s.everyDay([0, 13]), 'à meia-noite e às 13h')
is('1h no singular', s.everyDay([1]), 'à 1h')

// o dia do hub começa no primeiro horário escolhido
is('6h: às 15h, o dia é o de hoje', [s.dayStart(sp(31, 15), [6]), s.beforeDawn(sp(31, 15), [6])], [sp(31, 6), false])
is('6h: de madrugada, o dia ainda é o de ontem', [s.dayStart(sp(31, 1), [6]), s.beforeDawn(sp(31, 1), [6])], [sp(30, 6), true])
is('meia-noite: não há madrugada do dia anterior', [s.dayStart(sp(31, 1), [0]), s.beforeDawn(sp(31, 1), [0])], [sp(31, 0), false])
is('dois horários: o dia começa no primeiro', s.dayStart(sp(31, 19), [6, 18]), sp(31, 6))
is('dois horários: o último horário é o das 18h', s.lastSlot(sp(31, 19), [6, 18]), sp(31, 18))
is('madrugada: o último horário é o de ontem', s.lastSlot(sp(31, 1), [6, 18]), sp(30, 18))
is('a próxima de dois horários', [s.nextSlot(sp(31, 10), [6, 18]), s.nextSlot(sp(31, 19), [6, 18])], [sp(31, 18), sp(32, 6)])

// a frase da caixa
is('caixa: meia-noite conta como hoje', s.willBe(sp(31, 15, 20), [0]), 'hoje, à meia-noite')
is('caixa: o horário de hoje que já passou', s.willBe(sp(31, 15, 20), [6]), 'amanhã, às 6h')
is('caixa: de madrugada', s.willBe(sp(31, 1), [6]), 'hoje, às 6h')
is('caixa: dois horários', s.willBe(sp(31, 15, 20), [6, 18]), 'hoje, às 18h')

// A próxima leitura, em uma função só: a que falta agora, a nova tentativa ou a do próximo horário.
// `due` é a busca devida que o hub diz (due_at); sem dizer nada aqui, é o último horário, que já
// valia. `due: null`: nenhuma. `next`: o próximo horário de quando a tela perguntou (next_at).
const read = (name, want, hours, now, last, { failed = false, retry, due, next } = {}) => {
  const owed = due === undefined ? s.lastSlot(now, hours) : due
  const t = { ...times(hours, retry), ...(owed && { due_at: new Date(owed).toISOString() }), ...(next && { next_at: new Date(next).toISOString() }) }
  is(name, s.nextRead(last, failed, t, now), want)
}
const failed = (name, want, hours, now, last, more) => read(name, want, hours, now, last, { failed: true, ...more })

// "... o hub procura de novo": a última leitura deu certo
read('6h, à tarde', 'amanhã cedo', [6], sp(31, 15), sp(31, 6, 10))
read('6h, de madrugada', 'hoje cedo', [6], sp(31, 1), sp(30, 6, 10))
read('meia-noite', 'à meia-noite', [0], sp(31, 15), sp(31, 0, 10))
read('dois horários, de manhã', 'às 18h', [6, 18], sp(31, 10), sp(31, 6, 10))
read('um horário à tarde, já passado', 'amanhã às 14h', [14], sp(31, 15), sp(31, 14, 10))
read('chegou a hora e o hub ainda não começou a ler', 'daqui a pouco', [6, 18], sp(31, 18, 5), sp(31, 6, 10))
read('um horário escolhido depois de passar não é devido (BR-058/E3)', 'amanhã cedo', [6, 18], sp(31, 18, 5), sp(31, 6, 10), { due: sp(31, 6) })
read('a hora chegou depois que a tela perguntou', 'daqui a pouco', [6, 18], sp(31, 18, 5), sp(31, 6, 10), { due: sp(31, 6), next: sp(31, 18) })

// quando o hub tenta de novo, dada a hora da última tentativa
failed('6h: antes das 7h, a hora que o hub diz', 'às 7h', [6], sp(31, 6, 20), sp(31, 6, 10), { retry: sp(31, 7) })
failed('6h: entre 7h e a segunda tentativa', 'daqui a pouco', [6], sp(31, 7, 30), sp(31, 6, 10))
failed('6h: depois da segunda tentativa', 'amanhã cedo', [6], sp(31, 12), sp(31, 7, 5))
failed('6h: de madrugada', 'às 6h', [6], sp(31, 1), sp(30, 7, 5))
failed('uma hora já passada não é promessa', 'daqui a pouco', [6], sp(31, 7, 30), sp(31, 6, 10), { retry: sp(31, 7) })
failed('meia-noite: antes da 1h', 'à 1h', [0], sp(31, 0, 30), sp(31, 0, 5), { retry: sp(31, 1) })
failed('meia-noite: já tentou', 'à meia-noite', [0], sp(31, 12), sp(31, 1, 5))
failed('dois horários: a próxima é hoje', 'às 18h', [6, 18], sp(31, 12), sp(31, 7, 5))
failed('dois horários seguidos: vale a outra busca', 'às 7h', [6, 7], sp(31, 6, 20), sp(31, 6, 10))
failed('um horário à tarde: a de amanhã', 'amanhã às 14h', [14], sp(31, 16), sp(31, 15, 5))
failed('18h05: a busca das 18h está por vir', 'daqui a pouco', [6, 18], sp(31, 18, 5), sp(31, 7, 5))
failed('18h05 com a hora escolhida depois de passar', 'amanhã cedo', [6, 18], sp(31, 18, 5), sp(31, 7, 5), { due: sp(31, 6) })
failed('dois horários seguidos: chegou o segundo', 'daqui a pouco', [6, 7], sp(31, 7, 5), sp(31, 6, 10))
failed('23h: a nova tentativa da meia-noite ainda não rodou', 'daqui a pouco', [23], sp(31, 0, 5), sp(30, 23, 10))
failed('23h: a nova tentativa já rodou', 'às 23h', [23], sp(31, 0, 30), sp(31, 0, 5))
failed('nenhuma busca devida ainda', 'amanhã às 18h', [18], sp(31, 19), sp(31, 6, 10), { due: null })
is('sem os horários do hub, sem promessa', s.nextRead(sp(31, 6, 10), true, null, sp(31, 6, 20)), '')

process.exit(failures ? 1 : 0)
