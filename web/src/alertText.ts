import type { EmailAlert, EmailAlertList } from './api'
import { day, dayMonth, daysAgo, hour, list, plural } from './ui'

// As frases dos alertas por e-mail (tela-alertas), usadas na lista, no alerta aberto e em Mais.
// "hoje", "ontem", "28/12". O ano só aparece quando já não dá para saber qual é.
export const when = (s: string) => daysAgo(s) < 2 || daysAgo(s) > 330 ? day(s) : dayMonth(s)
const isDate = (s: string) => daysAgo(s) >= 2
// "hoje, 8h12"
export const moment = (s: string) => `${when(s)}, ${hour(s)}`
// "hoje, 9h05", "ontem, 9h05", "em 20/12"
export const since = (s: string) => isDate(s) ? `em ${when(s)}` : moment(s)
// "do LinkedIn", "do LinkedIn e do Indeed". O hub não sabe se o nome pede "do" ou "da".
export const of = (...names: string[]) => list(names.map((n) => `do ${n}`))
const pausedText = (a: EmailAlert) => `Você pausou ${isDate(a.paused_at) ? 'em ' : ''}${when(a.paused_at)}`

// O que a linha diz. `need` é o que precisa do usuário, em caramelo.
export function rowText(a: EmailAlert): { need?: string; me?: string } {
  switch (a.state) {
    // na correção a data de criação é antiga e não diz nada
    case 'conferir': return { need: 'Confira o que o Claude leu', me: a.approved_at ? undefined : `Criado ${since(a.created_at)}` }
    case 'nao_le': return { need: `Não consigo ler desde ${when(a.since)}`, me: a.last_jobs_at ? `Última leitura boa: ${when(a.last_jobs_at)}` : undefined }
    case 'aguardando': return { me: a.approved_version > 1 ? `Entra com a versão ${a.approved_version} do código` : `Conferido ${since(a.approved_at)}` }
    case 'parado': return { me: a.last_message_at ? `Última leitura: ${moment(a.last_message_at)}` : undefined }
    case 'pausado': return { me: pausedText(a) }
    case 'sem_email': return { me: `Sem e-mail desde ${when(a.last_message_at || a.approved_at)}` }
    case 'sem_vagas': return { me: `Sem vagas desde ${when(a.last_jobs_at || a.approved_at)}. Os e-mails de depois não traziam vaga` }
    case 'funcionando': {
      const sent = a.new_7d === 0 ? 'Nenhuma foi' : a.new_7d === 1 ? '1 foi' : `${a.new_7d} foram`
      return { me: `${sent} para Novas em 7 dias.${a.last_message_at ? ` Último e-mail ${moment(a.last_message_at)}` : ''}` }
    }
  }
}

// Os conferidos: sem nenhum (o conferido foi apagado) não há o que instalar, mesmo havendo uma versão do código.
export const approvedNames = (l: EmailAlertList) => l.alerts.filter((a) => a.approved_at).map((a) => a.name)

// A frase do item em Mais: o que mais importa primeiro.
export function alertsSummary(l: EmailAlertList | null): string {
  const usual = 'Vagas que chegam no seu Gmail'
  if (!l?.alerts?.length) return usual
  if (l.key.status === 'expired') return `A chave venceu em ${dayMonth(l.key.expires_at)}`
  if (l.key.status === 'revoked') return 'A chave foi revogada'
  if (l.code.stopped) return 'O código parou de rodar'
  if (l.code.latest > 0 && !l.code.installed && approvedNames(l).length) return 'Falta instalar o código'
  if (l.key.status === 'expiring') return l.key.days_left < 1 ? 'A chave vence hoje' : `A chave vence em ${plural(l.key.days_left, 'dia', 'dias')}`
  const n = l.alerts.filter((a) => a.state === 'conferir' || a.state === 'nao_le').length
  return n ? plural(n, 'alerta precisa de atenção', 'alertas precisam de atenção') : usual
}

// "desde as 9h", "desde a 1h", "desde ontem", "desde 30/12"
export const sinceHour = (s: string) => daysAgo(s) > 0 ? when(s) : `${new Date(s).getHours() < 2 ? 'a' : 'as'} ${hour(s)}`

// O aviso no topo da lista: um só, o primeiro que servir. `page` é o endereço que ele abre.
export function alertsNote(l: EmailAlertList | null): { title: string; text: string; label: string; page: 'chave' | 'parou' | 'instalar' } | null {
  if (!l?.alerts?.length) return null
  const { key, code } = l
  const swap = { label: 'Trocar a chave', page: 'chave' as const }
  const install = { label: 'Instalar', page: 'instalar' as const }
  if (key.status === 'expired') return { title: `A chave venceu em ${dayMonth(key.expires_at)}`, text: 'As vagas por e-mail não chegam mais.', ...swap }
  if (key.status === 'revoked') return { title: 'A chave foi revogada', text: 'As vagas por e-mail não chegam mais.', ...swap }
  if (code.stopped) return { title: `O código não roda desde ${sinceHour(code.last_run_at)}`, text: 'Nenhum alerta está sendo lido.', label: 'Ver o que fazer', page: 'parou' }
  const names = approvedNames(l)
  if (code.latest > 0 && !code.installed && names.length) {
    return { title: 'Falta instalar o código', text: names.length === 1 ? `O alerta ${of(names[0])} está pronto. Instale para ele funcionar.` : `Os alertas ${of(...names)} estão prontos. Instale para eles funcionarem.`, ...install }
  }
  if (key.status === 'expiring') return { title: key.days_left < 1 ? 'A chave vence hoje' : `A chave vence em ${plural(key.days_left, 'dia', 'dias')}`, text: 'Sem ela, o hub para de receber as vagas.', ...swap }
  if (code.installed && code.latest > code.installed) {
    const brings = code.adds.length ? `A versão ${code.latest} traz ${code.adds.length === 1 ? 'o alerta' : 'os alertas'} ${of(...code.adds)}.` : `A versão nova é a ${code.latest}.`
    return { title: 'Há uma versão nova do código', text: `${brings} Você usa a ${code.installed}.`, ...install }
  }
  return null
}
