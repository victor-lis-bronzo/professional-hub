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
export type Link = { id: string; label: string; url: string; purpose: string }
export type JobDetail = {
  job: Job
  company: { id: string; name: string; website?: string; notes?: string; links?: Link[] }
  applications?: { id: string; status: string }[]
  duplicates?: Job[]
  events: { id: string; kind: string; from?: string; to: string; actor: string; note?: string; at: string }[]
}
