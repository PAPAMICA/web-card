export class ApiError extends Error {
  status: number
  code: string
  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

type Body = Record<string, unknown> | unknown[] | FormData | undefined

async function request<T>(method: string, path: string, body?: Body): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  // Some reverse proxies reject PUT/PATCH/DELETE outright; the server honours this override on POST.
  if (method !== 'GET' && method !== 'POST') headers['X-HTTP-Method-Override'] = method
  const init: RequestInit = { method: method === 'GET' ? 'GET' : 'POST', credentials: 'same-origin', headers }
  if (body instanceof FormData) {
    init.body = body
  } else if (body !== undefined) {
    init.body = JSON.stringify(body)
    headers['Content-Type'] = 'application/json'
  }
  let res: Response
  try {
    res = await fetch('/api' + path, init)
  } catch {
    throw new ApiError(0, 'network', 'network error')
  }
  const text = await res.text()
  let json: unknown = undefined
  if (text) {
    try {
      json = JSON.parse(text)
    } catch {
      json = undefined
    }
  }
  if (!res.ok) {
    const j = (json ?? {}) as { code?: string; error?: string }
    // A 403 without the API's JSON body was produced upstream (proxy/WAF), not by a permission check.
    const fallback = res.status === 403 && !j.code ? 'blocked' : statusCode(res.status)
    throw new ApiError(res.status, j.code || fallback, j.error || res.statusText)
  }
  return json as T
}

function statusCode(status: number): string {
  switch (status) {
    case 401:
      return 'unauthorized'
    case 403:
      return 'forbidden'
    case 404:
      return 'not_found'
    case 409:
      return 'conflict'
    case 413:
      return 'too_large'
    case 429:
      return 'rate_limited'
    default:
      return status >= 500 ? 'server' : 'invalid'
  }
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: Body) => request<T>('POST', path, body ?? {}),
  put: <T>(path: string, body?: Body) => request<T>('PUT', path, body ?? {}),
  del: <T>(path: string) => request<T>('DELETE', path),
  upload: <T>(path: string, file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    return request<T>('POST', path, fd)
  },
}

export function qs(params: Record<string, string | number | boolean | undefined>): string {
  const u = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '') continue
    u.set(k, typeof v === 'boolean' ? (v ? '1' : '0') : String(v))
  }
  const s = u.toString()
  return s ? '?' + s : ''
}
