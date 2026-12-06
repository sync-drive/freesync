import { useState, type ReactNode } from "react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Toaster } from "@/components/ui/toast"
import { ThemeProvider } from "@/features/theme/theme"

export function AppProviders({ children }: { children: ReactNode }) {
  const [client] = useState(() => new QueryClient({
    defaultOptions: {
      queries: { retry: false, refetchOnWindowFocus: false },
    },
  }))

  return (
    <ThemeProvider>
      <QueryClientProvider client={client}>
        <Toaster timeout={6000}>{children}</Toaster>
      </QueryClientProvider>
    </ThemeProvider>
  )
}
