// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies
import { en, type Messages } from "./en"

export type { Messages }
export type Locale = "en"

export function useLocale(): Locale {
  return "en"
}

export function currentLocale(): Locale {
  return "en"
}

export function useT(): Messages {
  return en
}

export function t(): Messages {
  return en
}
