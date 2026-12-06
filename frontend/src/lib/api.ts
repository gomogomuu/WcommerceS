import type {
  AuthenticationResponse,
  Product,
  ProductListResponse,
  Transaction,
  TransactionListResponse,
  TransactionStatus,
} from '@/lib/types'

export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8090'

const ACCESS_TOKEN_KEY = 'wcommerces.accessToken'

export const UNAUTHORIZED_EVENT = 'wcommerces:unauthorized'

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export function readAccessToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export function writeAccessToken(token: string | null) {
  if (token === null) {
    localStorage.removeItem(ACCESS_TOKEN_KEY)
    return
  }

  localStorage.setItem(ACCESS_TOKEN_KEY, token)
}

export function resolveImageUrl(imageUrl: string): string {
  if (!imageUrl) {
    return ''
  }

  if (imageUrl.startsWith('http://') || imageUrl.startsWith('https://')) {
    return imageUrl
  }

  return `${API_BASE_URL}${imageUrl}`
}

type RequestOptions = {
  method?: string
  body?: unknown
  formData?: FormData
  authenticated?: boolean
}

async function request<T>(
  path: string,
  { method = 'GET', body, formData, authenticated = false }: RequestOptions = {},
): Promise<T> {
  const headers = new Headers()

  if (authenticated) {
    const token = readAccessToken()

    if (token) {
      headers.set('Authorization', `Bearer ${token}`)
    }
  }

  if (body !== undefined) {
    headers.set('Content-Type', 'application/json')
  }

  let response: Response

  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers,
      body: formData ?? (body === undefined ? undefined : JSON.stringify(body)),
    })
  } catch {
    throw new ApiError(
      0,
      'Tidak bisa terhubung ke server. Pastikan backend sedang berjalan.',
    )
  }

  if (response.status === 401 && authenticated) {
    window.dispatchEvent(new Event(UNAUTHORIZED_EVENT))
  }

  if (response.status === 204) {
    return undefined as T
  }

  const payload = await response.json().catch(() => null)

  if (!response.ok) {
    const message =
      payload && typeof payload === 'object' && 'error' in payload
        ? String((payload as { error: unknown }).error)
        : `Permintaan gagal (${response.status})`

    throw new ApiError(response.status, message)
  }

  return payload as T
}

export const api = {
  register(username: string, password: string) {
    return request<AuthenticationResponse>('/api/auth/register', {
      method: 'POST',
      body: { username, password },
    })
  },

  login(username: string, password: string) {
    return request<AuthenticationResponse>('/api/auth/login', {
      method: 'POST',
      body: { username, password },
    })
  },

  listProducts(params: {
    q?: string
    category?: string
    sort?: string
    mine?: boolean
  }) {
    const search = new URLSearchParams()

    if (params.q) search.set('q', params.q)
    if (params.category) search.set('category', params.category)
    if (params.sort) search.set('sort', params.sort)
    if (params.mine) search.set('mine', 'true')

    const query = search.toString()

    return request<ProductListResponse>(
      `/api/products${query ? `?${query}` : ''}`,
      { authenticated: params.mine === true },
    )
  },

  getProduct(productId: string) {
    return request<Product>(`/api/products/${productId}`)
  },

  createProduct(form: FormData) {
    return request<Product>('/api/products', {
      method: 'POST',
      formData: form,
      authenticated: true,
    })
  },

  updateProduct(productId: string, form: FormData) {
    return request<Product>(`/api/products/${productId}`, {
      method: 'PUT',
      formData: form,
      authenticated: true,
    })
  },

  deleteProduct(productId: string) {
    return request<void>(`/api/products/${productId}`, {
      method: 'DELETE',
      authenticated: true,
    })
  },

  listTransactions() {
    return request<TransactionListResponse>('/api/transactions', {
      authenticated: true,
    })
  },

  checkout(payload: {
    shippingAddress: string
    notes: string
    items: { productId: string; quantity: number }[]
  }) {
    return request<Transaction>('/api/transactions', {
      method: 'POST',
      body: payload,
      authenticated: true,
    })
  },

  updateTransactionStatus(transactionId: string, status: TransactionStatus) {
    return request<Transaction>(`/api/transactions/${transactionId}/status`, {
      method: 'PATCH',
      body: { status },
      authenticated: true,
    })
  },
}
