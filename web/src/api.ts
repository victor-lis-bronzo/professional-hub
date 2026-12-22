// Cliente da API do hub. O token fica só na sessão do navegador.
export const getToken = () => sessionStorage.getItem('hub-token') ?? ''
export const setToken = (t: string) => sessionStorage.setItem('hub-token', t)

async function raw(method: string, path: string, body?: unknown): Promise<Response> {
  return fetch('/api' + path, {
    method,
    headers: { Authorization: `Bearer ${getToken()}`, 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}

export async function login(username: string, password: string, code: string): Promise<void> {
  const res = await fetch('/api/auth/login', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password, code }),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error ?? `erro ${res.status}`)
  setToken(data.token)
}

export async function logout(): Promise<void> {
  await raw('POST', '/auth/logout').catch(() => undefined)
  sessionStorage.removeItem('hub-token')
}

export async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res = await raw(method, path, body)
  let data = await res.json().catch(() => ({}))
  // Ação destrutiva ou emissão de token pede MFA recente: pergunta o código e repete.
  if (res.status === 403 && data.code === 'mfa_recente') {
    const code = window.prompt('Esta ação pede confirmação. Digite o código de 6 dígitos do app autenticador:')
    if (!code) throw new Error('ação cancelada: o código MFA não foi informado')
    const re = await raw('POST', '/auth/reauth', { code: code.trim() })
    if (!re.ok) throw new Error((await re.json().catch(() => ({}))).error ?? 'código inválido')
    res = await raw(method, path, body)
    data = await res.json().catch(() => ({}))
  }
  if (res.status === 401) {
    sessionStorage.removeItem('hub-token')
    window.dispatchEvent(new Event('hub-logout'))
  }
  if (!res.ok) throw new Error(data.error ?? `erro ${res.status}`)
  return data as T
}

export type Params = { contrato?: string; remoto?: boolean; nivel?: string; stack?: string[]; outros?: string }
export type Criteria = { id: string; name: string; description: string; params?: Params; active: boolean; updated_at: string }
export type Change = { id: string; action: string; name: string; description: string; at: string }

export type Job = {
  id: string; company_id: string; company_name: string; title: string; url: string; description?: string; location?: string
  compat_score?: number; compat_note?: string; compat_origin?: string
  quality_score?: number; quality_note?: string; quality_origin?: string
  my_score?: number; my_note?: string
  origin: string; status: string; discard_suggested_reason?: string; discard_reason?: string; created_at: string
}
export type Link = { id: string; label: string; url: string; purpose: string; origin?: string }
export type FileItem = { id: string; label: string; filename: string; mime_type: string; size_bytes: number; origin: string; created_at: string }
export type JobDetail = {
  job: Job
  company: { id: string; name: string; website?: string; notes?: string; links?: Link[]; files?: FileItem[] }
  applications?: { id: string; status: string }[]
  duplicates?: Job[]
  events: { id: string; kind: string; from?: string; to: string; actor: string; note?: string; at: string }[]
}

export type Application = {
  id: string; job_id: string; job_title: string; company_name: string; status: string
  cv_data?: unknown; cv_filename: string; cv_template_version: string; cv_compiler_version: string; cv_hash?: string; sent_at?: string
  created_at: string; updated_at: string
}
export type Annotation = {
  id: string; application_id: string; kind: string; title?: string; body?: string; happened_at: string; origin: string; created_at: string; updated_at: string
}
export type ApplicationDetail = { application: Application; job: Job; company: JobDetail['company']; files?: FileItem[]; events: JobDetail['events']; annotations: Annotation[] }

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
