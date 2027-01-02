import { of } from './alertText'
import type { EmailAlertList } from './api'
import { day, dayMonth, daysAgo, hour } from './ui'

// O que Novas diz quando os alertas por e-mail param (tela-alertas-avisos). Um aviso só: o primeiro
// que valer, do que para tudo ao que para um alerta.
export type AlertNotice = { title: string; text: string; label: string; href: string }

// "hoje", "ontem" ou "28/12", sem o ano: o aviso é sempre recente.
const since = (t: string) => daysAgo(t) < 2 ? day(t) : dayMonth(t)

// "as 9h", "a 1h", "ontem, 9h", "28/12, 9h": o que vem depois de "desde".
function sinceHour(t: string): string {
  const h = hour(t)
  if (daysAgo(t) === 0) return `${/^[01]h/.test(h) ? 'a' : 'as'} ${h}`
  return `${since(t)}, ${h}`
}

export function alertNotice(r: EmailAlertList): AlertNotice | null {
  const gone = 'As vagas por e-mail não chegam mais.'
  const swap = { label: 'Trocar a chave', href: '#/alertas/chave' }
  if (r.alerts.some((a) => a.approved_version > 0 && !a.paused_at)) {
    if (r.key.status === 'expired') return { title: `A chave dos alertas venceu em ${dayMonth(r.key.expires_at)}`, text: gone, ...swap }
    if (r.key.status === 'revoked') return { title: 'A chave dos alertas foi revogada', text: gone, ...swap }
    if (r.code.stopped) return { title: 'Os alertas por e-mail pararam', text: `O código não roda desde ${sinceHour(r.code.last_run_at)}.`, label: 'Ver o que fazer', href: '#/alertas/parou' }
  }
  const unread = r.alerts.filter((a) => a.state === 'nao_le')
  if (unread.length === 0) return null
  if (unread.length === 1) return { title: `O alerta ${of(unread[0].name)} parou`, text: `Não consigo ler os e-mails desde ${since(unread[0].since)}.`, label: 'Ver o alerta', href: `#/alertas/${unread[0].id}` }
  return { title: `${unread.length} alertas por e-mail pararam`, text: `Não consigo ler os e-mails ${of(...unread.map((a) => a.name))}.`, label: 'Ver os alertas', href: '#/alertas' }
}
