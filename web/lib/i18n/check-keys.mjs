// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies
// The interface has one English catalog. Fail if Chinese text returns to it.
import fs from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const here = path.dirname(fileURLToPath(import.meta.url))
const english = fs.readFileSync(path.join(here, "en.ts"), "utf8")
if (/[\u3400-\u9fff]/u.test(english)) {
  console.error("Chinese characters found in the English catalog")
  process.exit(1)
}
console.log("i18n: English catalog checked")
