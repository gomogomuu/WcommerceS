import { useEffect } from 'react'
import {
  BrowserRouter,
  Link,
  Route,
  Routes,
  useLocation,
} from 'react-router-dom'

import { AppLayout } from '@/components/layout/app-layout'
import { RequireAuth } from '@/components/require-auth'
import { Button } from '@/components/ui/button'
import { Toaster } from '@/components/ui/sonner'
import { AuthProvider } from '@/context/auth-context'
import { CartProvider } from '@/context/cart-context'
import { AdminPage } from '@/pages/admin-page'
import { CartPage } from '@/pages/cart-page'
import { CatalogPage } from '@/pages/catalog-page'
import { LoginPage } from '@/pages/login-page'
import { OrdersPage } from '@/pages/orders-page'
import { ProductDetailPage } from '@/pages/product-detail-page'
import { RegisterPage } from '@/pages/register-page'

function ScrollToTop() {
  const { pathname } = useLocation()

  useEffect(() => {
    window.scrollTo(0, 0)
  }, [pathname])

  return null
}

function NotFoundPage() {
  return (
    <div className="flex flex-col items-center gap-4 py-24 text-center">
      <p className="text-5xl font-bold text-primary">404</p>
      <p className="text-muted-foreground">
        Halaman yang kamu cari tidak ada.
      </p>
      <Button asChild>
        <Link to="/">Kembali ke katalog</Link>
      </Button>
    </div>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <CartProvider>
          <ScrollToTop />

          <Routes>
            <Route element={<AppLayout />}>
              <Route index element={<CatalogPage />} />
              <Route
                path="products/:productId"
                element={<ProductDetailPage />}
              />
              <Route path="login" element={<LoginPage />} />
              <Route path="register" element={<RegisterPage />} />

              <Route
                path="cart"
                element={
                  <RequireAuth role="buyer">
                    <CartPage />
                  </RequireAuth>
                }
              />
              <Route
                path="orders"
                element={
                  <RequireAuth role="buyer">
                    <OrdersPage />
                  </RequireAuth>
                }
              />
              <Route
                path="admin"
                element={
                  <RequireAuth role="admin">
                    <AdminPage />
                  </RequireAuth>
                }
              />

              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Routes>

          <Toaster />
        </CartProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}
