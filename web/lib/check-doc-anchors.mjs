// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies
// Check every in-app guide anchor against the current English guide.
import fs from "node:fs"
import path from "node:path"
import { fileURLToPath } from "node:url"

const here = path.dirname(fileURLToPath(import.meta.url))
const guide = path.join(here, "..", "..", "docs", "guide.md")
const table = fs.readFileSync(path.join(here, "docs.ts"), "utf8")
const anchors = [...table.matchAll(/^  [a-zA-Z]+: "([^"]+)",?$/gm)].map((m) => m[1])

function slugs(file) {
  const out = new Set()
  for (const line of fs.readFileSync(file, "utf8").split("\n")) {
    const match = line.match(/^#{1,6}\s+(.*?)\s*$/)
    if (!match) continue
    out.add(
      match[1]
        .toLowerCase()
        .replace(/[^\p{L}\p{M}\p{N}\p{Pc}\- ]/gu, "")
        .replace(/ /g, "-")
    )
  }
  return out
}

if (!fs.existsSync(guide)) {
  console.error("Missing docs/guide.md")
  process.exit(1)
}
const headings = slugs(guide)
const missing = anchors.filter((anchor) => !headings.has(anchor))
for (const anchor of missing) console.error("Missing guide heading #" + anchor)
if (missing.length) process.exit(1)
console.log("doc anchors: " + anchors.length + " topics match the guide headings")
