import { ask } from './ui'

// Cliente da API do hub. O token fica só na sessão do navegador.
export const getToken = () => sessionStorage.getItem('hub-token') ?? ''
export const setToken = (t: string) => sessionStorage.setItem('hub-token', t)

// Tira o prefixo técnico das mensagens do servidor.
const plain = (m: string) => m.replace(/^dados inválidos: /, '')

async function raw(method: string, path: string, body?: unknown): Promise<Response> {
  return fetch('/api' + path, {
    method,
    headers: { Authorization: `Bearer ${getToken()}`, 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => { throw new Error('Sem conexão com o hub. Tente de novo.') })
}

// O login acontece no Cognito: o hub leva até lá e, na volta, entrega a sessão uma vez.
export function startLogin(): void {
  sessionStorage.setItem('hub-volta', window.location.hash)
  window.location.assign('/auth/login')
}

export async function claimSession(): Promise<void> {
  const res = await fetch('/api/auth/session', { method: 'POST' })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error ?? `erro ${res.status}`)
  setToken(data.token)
}

export async function logout(): Promise<void> {
  await raw('POST', '/auth/logout').catch(() => undefined)
  sessionStorage.removeItem('hub-token')
}

// `askLogin: false`: quem chama trata a recusa por login antigo, sem a caixa de entrar de novo.
export async function call<T>(method: string, path: string, body?: unknown, { askLogin = true } = {}): Promise<T> {
  const res = await raw(method, path, body)
  const data = await res.json().catch(() => ({}))
  // Ação destrutiva ou emissão de token pede login recente: entra de novo no Cognito.
  if (askLogin && res.status === 403 && data.code === 'mfa_recente') {
    if (await ask({ title: 'Entre de novo para continuar', body: 'Esta ação pede um login recente. Depois de entrar, repita a ação.', confirm: 'Entrar de novo' })) {
      await logout()
      startLogin()
    }
    throw new Error('ação não executada: é preciso entrar de novo')
  }
  if (res.status === 401) {
    sessionStorage.removeItem('hub-token')
    window.dispatchEvent(new Event('hub-logout'))
  }
  if (!res.ok) throw Object.assign(new Error(data.error ? plain(data.error) : `erro ${res.status}`), { status: res.status, data })
  return data as T
}

export type Params = { contrato?: string; remoto?: boolean; nivel?: string; stack?: string[]; outros?: string }
export type Minimums = { hours: number | null; benefits: number | null; reputation: number | null }
type Rule = { name: string; description: string; params?: Params; role: 'obrigatorio' | 'tamanho'; minimums: Minimums; shows_first: boolean }
export type Criteria = Rule & { id: string; active: boolean; updated_at: string }
export type Change = Rule & { id: string; action: string; active?: boolean; actor: string; reason?: string; at: string; can_undo?: boolean }
// Resumo da regra em uso, calculado pelo hub: a mesma que monta a fila de vagas.
export type Rules = { must: string[]; minimums: Minimums; by_size: boolean; first: string[]; later: string[] }

// O que o usuário quer ver, e o efeito de mudar nas vagas já lidas.
export type Preferences = {
  areas: string[]; levels: string[]; contracts: string[]; modes: string[]; cities: string[]
  saved: boolean; updated_at: string; updated_by: string
}
export type Effect = { back: number; leave: number; token: string }

export type PointKey = 'horario' | 'beneficios' | 'qualidade'
export type RatingScope = 'geral' | 'ti' | 'outro_setor' | 'nao_se_sabe'
export type Point = { key: PointKey; score: number | null; min: number | null; source?: 'vaga' | 'empresa'; scope?: RatingScope; rated_at?: string; released?: boolean }
export type Fit = { group: 'primeiro' | 'depois' | 'unico' | 'confirmar' | 'abaixo'; points: Point[]; missing?: string[]; required?: string; size_name?: string }
// Por que a vaga entrou: notas e mínimos do dia do registro, que nunca mudam.
export type Entry = Fit & { must?: string[]; compat?: number; at: string }

export type Job = {
  id: string; company_id: string; company_name: string; title: string; url: string; description?: string; location?: string
  compat_score?: number; compat_note?: string; compat_origin?: string
  quality_score?: number; quality_note?: string; quality_origin?: string
  hours_score?: number; hours_note?: string; hours_origin?: string
  benefits_score?: number; benefits_note?: string; benefits_origin?: string
  company_size?: string; fit?: Fit; past_attempts?: number; pending_application?: boolean
  my_score?: number; my_note?: string
  origin: string; status: string; discard_suggested_reason?: string; discard_reason?: string; created_at: string
}
export type CompanyRating = {
  id: string; company_id: string; kind: PointKey; score: number | null; note: string
  origin: 'agente' | 'usuario'; scope: RatingScope; created_at: string
}
export type SourcePlatform = 'greenhouse' | 'lever' | 'ashby' | 'pagina'
export type SourceStatus = 'sem_adaptador' | 'com_erro' | 'vazia_suspeita' | 'parcial' | 'vencida' | 'em_dia' | 'sem_fonte'
export type CompanySource = {
  id: string; company_id: string; url: string; platform: SourcePlatform; identifier?: string
  active: boolean; created_by: 'agente' | 'usuario'
  active_changed_by?: 'agente' | 'usuario' // ausente: autor desconhecido
  last_checked_at?: string; collected_at?: string; collect_failed?: boolean; last_result: '' | 'ok' | 'erro' | 'parcial'
  announced_count?: number // em leitura pela metade: quantas a página anuncia
  last_count: number; usual_count: number; error_text?: string; created_at: string
}
export type WatchlistSource = CompanySource & {
  status: SourceStatus
  new_count?: number // vagas novas lidas dela, ainda sem nota
  last_ok_at?: string // última leitura boa, até o fim
}
export type WatchlistCompany = {
  id: string; name: string; watched: boolean
  status: SourceStatus | ''; sources: WatchlistSource[]
}
export type WatchlistTotals = {
  watched_companies: number; sources: number; problems: number; without_source: number
}
export type WatchlistOverview = {
  companies: WatchlistCompany[]
  totals: WatchlistTotals
}
export type Company = {
  id: string; name: string; website?: string; notes?: string
  size?: string; size_origin?: string; watched?: boolean
  my_score?: number; my_note?: string
  suggestion?: 'sugerida' | 'recusada'
  links?: Link[]; files?: FileItem[]; created_at: string; updated_at: string
}
export type CompanySummary = Company & {
  ratings: Partial<Record<PointKey, CompanyRating>>
  job_count: number
  application_count: number
  approved_count?: number
  review_count?: number // para decidir, sem as barradas pelo mínimo
}
export type SuggestedCompany = {
  id: string; name: string; website?: string; size?: string
  reason: string; job_page: string; daily: boolean; suggested_at: string
  ratings: Partial<Record<PointKey, CompanyRating>>
}
export type CompanyDetail = Company & {
  ratings: Partial<Record<PointKey, CompanyRating>>
  rating_history: CompanyRating[]
  jobs: Job[]
  applications: Application[]
}
export type FoundJob = {
  id: string; company_id: string; company_name: string; title: string; url: string
  location?: string; description?: string; state: string; reason?: string
  compat_score?: number; compat_note?: string; job_id?: string; source_id?: string; created_at: string; updated_at: string
  found_by?: 'claude' // achada em uma varrida; ausente, pelo hub
  facts?: Facts
}

// Ficha do anúncio: valores literais. Campo ausente = não informado.
export type Fact = { value: string; origin: 'campo' | 'titulo' | 'texto' }
export type Facts = {
  work_mode?: Fact; contract?: Fact; level?: Fact; weekly_hours?: Fact; location?: Fact; salary?: Fact; published_at?: Fact
  technologies?: Fact[]
}
export type WorkMode = 'remoto' | 'hibrido' | 'presencial'
// `summary` é o resumo montado pelo hub, só com palavras do anúncio; `order`, o lugar e o motivo na lista.
export type Summary = { facts: Facts; asks: string[]; offers: string[]; missing: string[]; split: boolean; shortened: boolean }
export type CollectedJob = FoundJob & {
  facts?: Facts; work_mode?: WorkMode; platform?: SourcePlatform
  alert_name?: string // veio de um alerta por e-mail
  interest?: boolean; in_doubt?: boolean; summary?: Summary; order?: { position: number; reason: string }
}

export type Link = { id: string; label: string; url: string; purpose: string; origin?: string }
export type FileItem = { id: string; label: string; filename: string; mime_type: string; size_bytes: number; origin: string; created_at: string }
export type JobDetail = {
  job: Job
  entry?: Entry
  company: { id: string; name: string; website?: string; notes?: string; links?: Link[]; files?: FileItem[] }
  applications?: { id: string; status: string }[]
  duplicates?: Job[]
  facts?: Facts // só nas vagas que vieram do coletor
  events: { id: string; kind: string; from?: string; to: string; actor: string; note?: string; at: string }[]
}

export type Application = {
  id: string; job_id: string; job_title: string; company_name: string; status: string
  cv_data?: unknown; cv_filename: string; cv_template_version: string; cv_compiler_version: string; cv_hash?: string; sent_at?: string
  created_at: string; updated_at: string
  ats_review?: Review // só enquanto pendente
  scheduled?: { kind: string; happened_at: string }[] // só na lista: anotações de ontem em diante
}
// Vaga aprovada que ainda não tem currículo, com o andamento que o agente avisou.
export type WaitingJob = {
  job_id: string; title: string; company_name: string; approved_at: string
  progress: { state: 'fazendo' | 'parou' | 'nao_deu_certo' | 'anuncio_fora_do_ar'; reason: string; started_at: string } | null
}
export type Finding = { term: string; detail: string; accepted?: boolean; choice?: 'incluir' | 'fora' }
export type Criterion = { key: string; status: 'passou' | 'corrigir' | 'lacuna' | 'lacuna_aceita' | 'aguardando'; detail?: string; present?: string[]; fixes?: Finding[]; gaps?: Finding[]; could?: Finding[] }
export type ScorePart = { key: string; points: number; max: number; detail: string; waiting?: boolean }
export type Score = { points: number; max: number; parts?: ScorePart[] } // max abaixo de 100: falta a revisão do agente
export type Review = {
  state: 'sem_revisao' | 'desatualizada' | 'falta_arquivo' | 'corrigir' | 'lacunas' | 'apto'
  cv_version: string; fixes: number; gaps: number; criteria: Criterion[]; accepted_at?: string; reviewed_at?: string; same_author?: boolean; has_file: boolean; score?: Score
}
export type Annotation = {
  id: string; application_id: string; kind: string; title?: string; body?: string; happened_at: string; origin: string; created_at: string; updated_at: string
}
export type CVChange = { parte: 'resumo' | 'destaques' | 'projetos'; antes?: string; agora?: string }
export type Proof = { exigencia: string; perfil_item_id: string; titulo: string }
export type ApplicationDetail = {
  application: Application; job: Job; company: JobDetail['company']; files?: FileItem[]; events: JobDetail['events']; annotations: Annotation[]
  mudancas?: CVChange[]; provas?: Proof[] // vazias nas candidaturas antigas
}

export async function upload(path: string, file: File, label: string): Promise<FileItem> {
  const form = new FormData()
  form.append('file', file)
  form.append('label', label)
  const res = await fetch('/api' + path, { method: 'POST', headers: { Authorization: `Bearer ${getToken()}` }, body: form })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error ?? `erro ${res.status}`)
  return data as FileItem
}

export async function downloadFile(f: FileItem): Promise<void> {
  const res = await fetch(`/api/files/${f.id}`, { headers: { Authorization: `Bearer ${getToken()}` } })
  if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error ?? `erro ${res.status}`)
  const url = URL.createObjectURL(await res.blob())
  const a = document.createElement('a')
  a.href = url
  a.download = f.filename
  a.click()
  URL.revokeObjectURL(url)
}

export type ApiToken = { id: string; name: string; scopes: string[]; created_at: string; expires_at: string; revoked_at?: string; last_used_at?: string }
export type OAuthClient = { id: string; name: string; redirect_uri: string; scopes: string[]; created_at: string; revoked_at?: string; last_used_at?: string }

const scopeNames: Record<string, string> = {
  'vagas:ler': 'Ler vagas e critérios', 'vagas:escrever': 'Registrar e avaliar vagas',
  'candidaturas:ler': 'Ler candidaturas e currículos', 'candidaturas:escrever': 'Registrar e editar candidaturas',
  'perfil:ler': 'Ler e exportar o perfil inteiro', 'perfil:escrever': 'Importar e editar o perfil',
  'criterios:escrever': 'Mudar critérios de busca, a seu pedido (opcional)',
  'alertas:entregar': 'Entregar vagas dos alertas',
}
export const scopeName = (s: string) => scopeNames[s] ?? s

export type ProfileCategory = { id: string; slug: string; name: string; description?: string; builtin: boolean; hidden: boolean; items: number }
export type ProfileItem = {
  id: string; category_id: string; ref: string; title: string; body?: string; proof?: string; source?: string
  status: string; visibility: string; origin: string; created_at: string; updated_at: string
}
export type ProfileQuestion = {
  id: string; kind: string; question: string; reason?: string; accept_label: string; reject_label: string
  item_id?: string; title?: string; changes?: { field: string; from?: string; to: string }[]; new_items?: string[]; created_at: string
}
export type Profile = { categories: ProfileCategory[]; items: ProfileItem[]; questions: ProfileQuestion[]; imports: { id: string; label: string; items: number; created_at: string }[] }
export type ItemChange = { id: string; action: string; actor: string; title: string; body?: string; proof?: string; status: string; visibility: string; at: string }

// Busca: uma rodada de leitura do hub, ou um pedido ao Claude (tela-buscas).
export type SearchItem = {
  id: string; kind: 'hub' | 'claude' | 'varrida' | 'email'; phrase: string; started_at: string; ended_at: string
  read: number; kept: number; problem: 'few' | 'failed' | null
  running: boolean // a leitura de hoje ainda não acabou
  stopped?: boolean // o hub reiniciou no meio: "Parou no meio"
  asked_by?: Asker // só na busca a pedido
  pages_read?: number // páginas que o hub leu nesta busca
}
export type Asker = 'usuario' | 'agente'
// A busca em andamento agora; `asked_by` vazio, é a do horário.
export type SearchProgress = { id: string; done: number; pages: number; asked_by: Asker | '' }
export type SearchList = { items: SearchItem[]; next: string | null; running?: SearchProgress | null; retry_at?: string | null }
export type CutKind = 'area' | 'nivel' | 'contrato' | 'lugar'
export type SearchPage = { source_id: string; company_name: string; url: string; problem: string; reason?: string; read: number; announced?: number }
// O dia de e-mail: `messages` e `alerts` são os e-mails lidos; `unread`, os alertas que falharam.
export type SearchEmail = { messages: number; alerts: { id: string; name: string }[]; unread: { id: string; name: string; messages: number }[] }
export type Search = SearchItem & {
  pages: number; seen: number; cuts: Record<CutKind, number>; new: number; in_doubt: number
  brought_back: Partial<Record<CutKind, number>>; pages_with_problem: SearchPage[]
  claude?: { suggested: number; unfit: number; left_for_later: number }
  suggested_companies?: number // da varrida
  email?: SearchEmail // só do dia de e-mail
}
export type CutJob = {
  id: string; company_name: string; title: string; url: string; reason: string; brought_back: boolean
  state: string // a situação agora: pode ter mudado desde o corte
  job_id?: string; facts?: Facts; work_mode?: WorkMode; text_deleted?: boolean
}
// A conferência semanal dos cortes (tela-conferir-cortes). Sem `job`, terminou, e vem `result`.
export type CutCheck = {
  id: string; total: number; answered: number; result?: { right: number; wrong: number; change_cuts: boolean }
  job: (CollectedJob & { cut_kind: CutKind }) | null
}

// Alertas por e-mail (wiki/concepts/alertas-por-email.md, "Rotas da tela").
export type AlertState = 'conferir' | 'pausado' | 'aguardando' | 'nao_le' | 'parado' | 'sem_email' | 'sem_vagas' | 'funcionando'
export type EmailAlert = {
  id: string; name: string; senders: string[]; state: AlertState; since: string; paused_at: string; archive: boolean
  created_at: string; approved_at: string; approved_version: number; last_message_at: string; last_jobs_at: string
  last_read: number; read_7d: number; new_7d: number; failed: number
}
export type AlertCode = { latest: number; installed: number; installed_at: string; last_run_at: string; adds: string[]; stopped: boolean }
export type AlertKey = { status: 'none' | 'ok' | 'expiring' | 'expired' | 'revoked'; expires_at: string; days_left: number; next: { created_at: string; expires_at: string } | null }
export type EmailAlertList = { alerts: EmailAlert[]; code: AlertCode; key: AlertKey }
export type AlertsCode = { version: number; source: string; manifest: string }
export type AlertsKey = { secret: string; expires_at: string }
export type AlertJob = { title: string; company: string; url: string; location?: string; work_mode?: string }
export type AlertRead = AlertJob & { outcome: 'nova' | 'vista' | 'cortada'; reason: string }
export type AlertMessage = { received_at: string; outcome: 'com_vagas' | 'sem_vagas' | 'nao_leu'; archived: boolean; search_id: string; jobs: AlertRead[] }
export type EmailAlertDetail = EmailAlert & {
  code: string; code_hash: string
  sample: { emails: number; from: string; to: string; without_jobs: number; chosen: { date: string; subject: string }; jobs: AlertJob[] }
  last_message: AlertMessage | null; last_good: AlertMessage | null
}
