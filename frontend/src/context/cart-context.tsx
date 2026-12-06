import {
  createContext,
  use,
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'

import { useAuth } from '@/context/auth-context'
import type { CartItem, Product } from '@/lib/types'

type CartContextValue = {
  items: CartItem[]
  totalQuantity: number
  totalAmount: number
  add: (product: Product, quantity: number) => void
  setQuantity: (productId: string, quantity: number) => void
  remove: (productId: string) => void
  clear: () => void
}

const CartContext = createContext<CartContextValue | null>(null)

function storageKeyFor(userId: string | undefined): string {
  return `wcommerces.cart.${userId ?? 'guest'}`
}

function readStoredCart(key: string): CartItem[] {
  const raw = localStorage.getItem(key)

  if (!raw) {
    return []
  }

  try {
    const parsed: unknown = JSON.parse(raw)

    return Array.isArray(parsed) ? (parsed as CartItem[]) : []
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const storageKey = storageKeyFor(user?.userId)

  const [items, setItems] = useState<CartItem[]>([])

  useEffect(() => {
    setItems(readStoredCart(storageKey))
  }, [storageKey])

  useEffect(() => {
    localStorage.setItem(storageKey, JSON.stringify(items))
  }, [storageKey, items])

  const add = useCallback((product: Product, quantity: number) => {
    setItems((current) => {
      const existing = current.find(
        (item) => item.productId === product.id,
      )

      if (existing) {
        return current.map((item) =>
          item.productId === product.id
            ? {
                ...item,
                quantity: Math.min(item.quantity + quantity, product.stock),
                price: product.price,
                stock: product.stock,
              }
            : item,
        )
      }

      return [
        ...current,
        {
          productId: product.id,
          name: product.name,
          price: product.price,
          imageUrl: product.imageUrl,
          stock: product.stock,
          quantity: Math.min(quantity, product.stock),
        },
      ]
    })
  }, [])

  const setQuantity = useCallback((productId: string, quantity: number) => {
    setItems((current) =>
      current.flatMap((item) => {
        if (item.productId !== productId) {
          return [item]
        }

        const clamped = Math.min(Math.max(quantity, 1), item.stock)

        return [{ ...item, quantity: clamped }]
      }),
    )
  }, [])

  const remove = useCallback((productId: string) => {
    setItems((current) =>
      current.filter((item) => item.productId !== productId),
    )
  }, [])

  const clear = useCallback(() => setItems([]), [])

  const value = useMemo<CartContextValue>(
    () => ({
      items,
      totalQuantity: items.reduce((sum, item) => sum + item.quantity, 0),
      totalAmount: items.reduce(
        (sum, item) => sum + item.price * item.quantity,
        0,
      ),
      add,
      setQuantity,
      remove,
      clear,
    }),
    [items, add, setQuantity, remove, clear],
  )

  return <CartContext value={value}>{children}</CartContext>
}

export function useCart(): CartContextValue {
  const context = use(CartContext)

  if (!context) {
    throw new Error('useCart must be used inside a CartProvider')
  }

  return context
}
