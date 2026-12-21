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
