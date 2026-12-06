export type Role = 'admin' | 'buyer'

export type AuthenticatedUser = {
  userId: string
  username: string
  role: Role
}

export type AuthenticationResponse = {
  accessToken: string
  tokenType: string
  expiresIn: number
  user: AuthenticatedUser
}

export type Product = {
  id: string
  productCategory: string
  name: string
  description: string
  price: number
  stock: number
  imageUrl: string
  sellerId: string
  sellerUsername: string
  createdAt: string
  updatedAt: string
}

export type ProductListResponse = {
  products: Product[]
  categories: string[]
  total: number
}

export type TransactionItem = {
  id: string
  transactionId: string
  productId: string
  productName: string
  productImageUrl: string
  productCategory: string
  sellerId: string
  priceAtPurchase: number
  quantity: number
  subtotal: number
}

export type TransactionStatus =
  | 'pending'
  | 'paid'
  | 'shipped'
  | 'completed'
  | 'cancelled'

export type Transaction = {
  id: string
  buyerId: string
  buyerUsername: string
  sellerIds: string[]
  shippingAddress: string
  notes: string
  totalAmount: number
  status: TransactionStatus
  createdAt: string
  updatedAt: string
  items: TransactionItem[] | null
}

export type TransactionListResponse = {
  transactions: Transaction[]
  total: number
}

export type CartItem = {
  productId: string
  name: string
  price: number
  imageUrl: string
  stock: number
  quantity: number
}
