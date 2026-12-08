// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

"use client"

import { BookOpen, CircleHelp } from "lucide-react"

import { docUrl, type DocTopic } from "@/lib/docs"
import { useT } from "@/lib/i18n"
import { cn } from "@/lib/utils"

/**
 * A link to a section of the guide on GitHub, opened in a
 * new window. "text" is a small "View guide" link; "icon" a help icon beside a
 * heading.
 */
export function DocLink({
  topic,
  variant = "text",
  className,
}: {
  topic: DocTopic
  variant?: "text" | "icon"
  className?: string
}) {
  const t = useT()
  const href = docUrl(topic)
  if (variant === "icon") {
    return (
      <a
        href={href}
        target="_blank"
        rel="noreferrer"
        aria-label={t.common.guideTitle}
        title={t.common.guideTitle}
        className={cn(
          "inline-flex size-5 shrink-0 items-center justify-center rounded-md text-foreground-subtle transition-colors hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none",
          className
        )}
      >
        <CircleHelp className="size-3.5" />
      </a>
    )
  }
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      title={t.common.guideTitle}
      className={cn(
        "inline-flex w-fit items-center gap-1 text-xs text-link hover:underline",
        className
      )}
    >
      <BookOpen className="size-3.5" />
      {t.common.guide}
    </a>
  )
}
