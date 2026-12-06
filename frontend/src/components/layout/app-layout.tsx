import { Outlet } from 'react-router-dom'

import { SiteHeader } from '@/components/layout/site-header'

export function AppLayout() {
  return (
    <div className="flex min-h-svh flex-col">
      <SiteHeader />

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:py-8">
        <Outlet />
      </main>

      <footer className="border-t py-6">
        <div className="mx-auto w-full max-w-6xl px-4 text-sm text-muted-foreground">
          WcommerceS
        </div>
      </footer>
    </div>
  )
}
