// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

"use client"

import { BrandLogo } from "@/components/brand-logo"
import { useT } from "@/lib/i18n"

// Sign-in, sign-up and setup: one centred form under the product name.
export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const t = useT()
  return (
    <main className="relative flex min-h-svh flex-col items-center justify-center px-4 py-10">
      <div className="mb-6 flex items-center gap-2">
        <BrandLogo className="size-9" />
        <span className="text-base font-semibold">{t.app.name}</span>
      </div>
      <div className="w-full max-w-sm rounded-2xl border bg-card p-6 shadow-card">
        {children}
      </div>
    </main>
  )
}
