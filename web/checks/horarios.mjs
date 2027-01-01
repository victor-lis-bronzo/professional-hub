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

// "... o hub procura de novo"
is('6h, à tarde', s.nextSearch(sp(31, 15), [6]), 'amanhã cedo')
is('6h, de madrugada', s.nextSearch(sp(31, 1), [6]), 'hoje cedo')
is('meia-noite', s.nextSearch(sp(31, 15), [0]), 'à meia-noite')
is('dois horários, de manhã', s.nextSearch(sp(31, 10), [6, 18]), 'às 18h')
is('um horário à tarde, já passado', s.nextSearch(sp(31, 15), [14]), 'amanhã às 14h')

// a frase da caixa
is('caixa: meia-noite conta como hoje', s.willBe(sp(31, 15, 20), [0]), 'hoje, à meia-noite')
is('caixa: o horário de hoje que já passou', s.willBe(sp(31, 15, 20), [6]), 'amanhã, às 6h')
is('caixa: de madrugada', s.willBe(sp(31, 1), [6]), 'hoje, às 6h')
is('caixa: dois horários', s.willBe(sp(31, 15, 20), [6, 18]), 'hoje, às 18h')

// quando o hub tenta de novo, dada a hora da última tentativa
const again = (last, t, now) => s.nextTry(last, t, now)
is('6h: antes das 7h, a hora que o hub diz', again(sp(31, 6, 10), times([6], sp(31, 7)), sp(31, 6, 20)), 'às 7h')
is('6h: entre 7h e a segunda tentativa', again(sp(31, 6, 10), times([6]), sp(31, 7, 30)), 'daqui a pouco')
is('6h: depois da segunda tentativa', again(sp(31, 7, 5), times([6]), sp(31, 12)), 'amanhã cedo')
is('6h: de madrugada', again(sp(30, 7, 5), times([6]), sp(31, 1)), 'às 6h')
is('uma hora já passada não é promessa', again(sp(31, 6, 10), times([6], sp(31, 7)), sp(31, 7, 30)), 'daqui a pouco')
is('meia-noite: antes da 1h', again(sp(31, 0, 5), times([0], sp(31, 1)), sp(31, 0, 30)), 'à 1h')
is('meia-noite: já tentou', again(sp(31, 1, 5), times([0]), sp(31, 12)), 'à meia-noite')
is('dois horários: a próxima é hoje', again(sp(31, 7, 5), times([6, 18]), sp(31, 12)), 'às 18h')
is('dois horários seguidos: vale a outra busca', again(sp(31, 6, 10), times([6, 7]), sp(31, 6, 20)), 'às 7h')
is('um horário à tarde: a de amanhã', again(sp(31, 15, 5), times([14]), sp(31, 16)), 'amanhã às 14h')
is('sem os horários do hub, sem promessa', again(sp(31, 6, 10), null, sp(31, 6, 20)), '')
process.exit(failures ? 1 : 0)
