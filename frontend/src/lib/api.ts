// Клиент HTTP API. Все запросы идут на тот же домен (/api), cookie сессии
// отправляется браузером автоматически; CSRF-токен добавляется к изменяющим запросам.

export type Status = 'new' | 'contacted' | 'invited' | 'rejected' | 'archived'

export const STATUS_TITLE: Record<Status, string> = {
  new: 'Новая',
  contacted: 'Связались',
  invited: 'Приглашён на тест',
  rejected: 'Отклонена',
  archived: 'В архиве',
}
export const STATUSES = Object.keys(STATUS_TITLE) as Status[]

export interface CalcSettings {
  defaultFee: number
  feeStep: number
  defaultPrice: number
  priceStep: number
  terms: number[]
  defaultTerm: number
  maxTermYears: number
}
/** Код определяет рисунок накопителя на чертеже сайта. */
export type StorageCode = 'flash' | 'ssd' | 'hdd' | 'phone'
export interface StorageKind {
  code: StorageCode
  label: string
  /** как подключается */
  connection: string
  /** чем удобен и что учесть */
  note: string
}
export interface Spec {
  label: string
  value: string
  preliminary: boolean
}
export interface Segment {
  code: string
  title: string
}
export interface PublicConfig {
  calc: CalcSettings
  storageKinds: StorageKind[]
  specs: Spec[]
  segments: Segment[]
  consentVersion: string
}

export interface RequestItem {
  id: number
  name: string
  email: string
  segment: string | null
  segmentTitle: string | null
  comment: string
  status: Status
  adminNote: string
  consentAt: string
  consentVersion: string
  utmSource: string | null
  createdAt: string
  updatedAt: string
}
export interface LogEntry {
  id: number
  fromStatus: Status | null
  toStatus: Status
  note: string
  changedBy: string | null
  changedAt: string
}
export interface RequestDetail {
  request: RequestItem
  log: LogEntry[]
  nextStatuses: Status[]
}
export interface RequestPage {
  items: RequestItem[]
  total: number
  page: number
  perPage: number
}
export interface Stats {
  total: number
  byStatus: Record<Status, number>
  bySegment: { code: string | null; title: string; count: number }[]
  byDay: { day: string; count: number }[]
}
export interface SiteSettings {
  calc: CalcSettings
  storageKinds: StorageKind[]
  specs: Spec[]
}

/** Ошибка API: код HTTP, машинный код ошибки и ошибки по полям. */
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> = {},
    public retryAfter?: number,
  ) {
    super(message)
  }
}

let csrfToken = ''
export function setCsrf(token: string) {
  csrfToken = token
}

export async function api<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (method !== 'GET' && csrfToken) headers['X-CSRF-Token'] = csrfToken
  let res: Response
  try {
    res = await fetch(path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      credentials: 'same-origin',
    })
  } catch {
    throw new ApiError(0, 'network', 'Нет связи с сервером. Проверь интернет и попробуй ещё раз.')
  }
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new ApiError(
      res.status,
      data.error ?? 'unknown',
      data.message ?? `Ошибка ${res.status}`,
      data.fields ?? {},
      Number(res.headers.get('Retry-After')) || undefined,
    )
  }
  return data as T
}

export interface CreateRequestBody {
  name: string
  email: string
  segment: string
  comment: string
  consent: boolean
  consentVersion: string
  utmSource: string
  website: string
}
export type CreateRequestResult = { status: 'created' | 'duplicate'; message: string; id?: number }

export const publicApi = {
  config: () => api<PublicConfig>('GET', '/api/public/config'),
  createRequest: (b: CreateRequestBody) => api<CreateRequestResult>('POST', '/api/requests', b),
}

export interface Me {
  email: string
  csrfToken: string
  expiresAt: string
}

export const adminApi = {
  login: (email: string, password: string) => api<Me>('POST', '/api/auth/login', { email, password }),
  logout: () => api<void>('POST', '/api/auth/logout'),
  me: () => api<Me>('GET', '/api/auth/me'),
  list: (q: URLSearchParams) => api<RequestPage>('GET', `/api/admin/requests?${q}`),
  get: (id: number) => api<RequestDetail>('GET', `/api/admin/requests/${id}`),
  update: (id: number, body: { status?: Status; note?: string }) =>
    api<RequestDetail>('PATCH', `/api/admin/requests/${id}`, body),
  remove: (id: number) => api<void>('DELETE', `/api/admin/requests/${id}`),
  stats: (days = 30) => api<Stats>('GET', `/api/admin/stats?days=${days}`),
  settings: () => api<SiteSettings>('GET', '/api/admin/settings'),
  saveSettings: (s: SiteSettings) => api<SiteSettings>('PUT', '/api/admin/settings', s),
  csvUrl: (q: URLSearchParams) => `/api/admin/requests.csv?${q}`,
}
