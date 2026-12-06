import { Monitor, Moon, Sun, type LucideIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/utils/cn"
import { useTheme, type Theme } from "./theme"

const options: Array<{ value: Theme; label: string; icon: LucideIcon }> = [
  { value: "system", label: "Use system theme", icon: Monitor },
  { value: "light", label: "Light theme", icon: Sun },
  { value: "dark", label: "Dark theme", icon: Moon },
]

export function ThemeToggle({ className }: { className?: string }) {
  const { theme, setTheme } = useTheme()

  return (
    <div
      className={cn("inline-flex shrink-0 items-center gap-0.5 rounded-xl border bg-muted/60 p-0.5 dark:border-foreground/20", className)}
      role="group"
      aria-label="Color theme"
    >
      {options.map(({ value, label, icon: Icon }) => (
        <Button
          key={value}
          type="button"
          variant="ghost"
          size="icon"
          aria-label={label}
          aria-pressed={theme === value}
          title={label}
          className="size-10 min-h-10 text-muted-foreground aria-pressed:bg-primary aria-pressed:text-primary-foreground aria-pressed:hover:bg-primary aria-pressed:hover:text-primary-foreground dark:aria-pressed:hover:bg-primary"
          onClick={() => setTheme(value)}
        >
          <Icon aria-hidden="true" className="size-4" />
        </Button>
      ))}
    </div>
  )
}
