import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import mark from "@branding/freesync-logo-transparent.png";
import { ThemeToggle } from "@/features/theme/theme-toggle";

export function DashboardLayout({
  navigation,
  sidebarFooter,
  title,
  children,
}: {
  navigation?: ReactNode;
  sidebarFooter?: ReactNode;
  title?: string;
  children: ReactNode;
}) {
  return (
    <div className="dashboard-shell">
      <a href="#dashboard-main" className="dashboard-skip">
        Skip to content
      </a>
      <aside className="dashboard-sidebar">
        <Link to="/" className="dashboard-brand">
          <img src={mark} alt="" className="size-7 rounded-md object-contain dark:invert" /> FreeSync
        </Link>
        {navigation && (
          <nav aria-label="Dashboard" className="dashboard-nav">
            {navigation}
          </nav>
        )}
        {sidebarFooter && <div className="mt-auto">{sidebarFooter}</div>}
      </aside>
      <div className="dashboard-workspace">
        <header className="dashboard-topbar justify-between gap-4">
          <span>{title ?? "Dashboard"}</span>
          <ThemeToggle />
        </header>
        <main id="dashboard-main" tabIndex={-1} className="dashboard-main">
          {children}
        </main>
      </div>
    </div>
  );
}
