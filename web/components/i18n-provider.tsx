// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies
"use client"

import * as React from "react"
import { t } from "@/lib/i18n"

export function I18nProvider({ children }: { children: React.ReactNode }) {
  React.useEffect(() => {
    document.documentElement.lang = "en"
    document.title = t().app.name
  }, [])
  return <>{children}</>
}
