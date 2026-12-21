// Cliente da API do hub. O token fica só na sessão do navegador.
export const getToken = () => sessionStorage.getItem('hub-token') ?? ''
export const setToken = (t: string) => sessionStorage.setItem('hub-token', t)

export async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: { Authorization: `Bearer ${getToken()}`, 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error ?? `erro ${res.status}`)
  return data as T
}

export type Params = { contrato?: string; remoto?: boolean; nivel?: string; stack?: string[]; outros?: string }
export type Criteria = { id: string; name: string; description: string; params?: Params; active: boolean; updated_at: string }
export type Change = { id: string; action: string; name: string; description: string; at: string }

export type Job = {
  id: string; company_id: string; company_name: string; title: string; url: string; description?: string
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
  cv_data?: unknown; cv_template_version: string; cv_compiler_version: string; cv_hash?: string; sent_at?: string
  created_at: string; updated_at: string
}
export type ApplicationDetail = { application: Application; files?: FileItem[]; events: JobDetail['events'] }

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
