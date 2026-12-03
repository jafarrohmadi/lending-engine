import React from 'react';
import {
  ExternalLink,
  Landmark,
  Layers,
  LayoutDashboard,
  LogOut,
  Settings,
  ShieldAlert,
  Wallet,
} from 'lucide-react';
import { AuthUser, EngineConfig } from '../types/lending';

export type ConsoleTabId =
  | 'dashboard'
  | 'loans'
  | 'collections'
  | 'accounting'
  | 'products'
  | 'settings';

export const ROLE_ALLOWED_TABS: Record<AuthUser['role'], ConsoleTabId[]> = {
  ADMIN: ['dashboard', 'loans', 'collections', 'accounting', 'products', 'settings'],
  OPS: ['dashboard', 'loans', 'accounting', 'products'],
  RISK: ['dashboard', 'loans', 'collections'],
  AUDITOR: ['dashboard', 'loans', 'collections', 'accounting', 'products'],
};

interface ConsoleSidebarProps {
  activeTab: ConsoleTabId;
  onSelectTab: (tab: ConsoleTabId) => void;
  engineConfig: EngineConfig;
  companyName: string;
  overdueCount: number;
  openCasesCount: number;
  onOpenLanding: () => void;
  onLogout: () => void;
}

export const ConsoleSidebar: React.FC<ConsoleSidebarProps> = ({
  activeTab,
  onSelectTab,
  engineConfig,
  companyName,
  overdueCount,
  openCasesCount,
  onOpenLanding,
  onLogout,
}) => {
  const sections: Array<{
    title: string;
    items: Array<{
      id: ConsoleTabId;
      label: string;
      icon: React.ComponentType<{ className?: string }>;
      badge?: number;
    }>;
  }> = [
    {
      title: 'Operations',
      items: [
        { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
        {
          id: 'loans',
          label: 'Loans & Servicing',
          icon: Wallet,
          badge: overdueCount > 0 ? overdueCount : undefined,
        },
        {
          id: 'collections',
          label: 'Collections',
          icon: ShieldAlert,
          badge: openCasesCount > 0 ? openCasesCount : undefined,
        },
      ],
    },
    {
      title: 'Finance & System',
      items: [
        { id: 'accounting', label: 'Accounting & Funding', icon: Landmark },
        { id: 'products', label: 'Products', icon: Layers },
        { id: 'settings', label: 'Settings & API', icon: Settings },
      ],
    },
  ];

  const role = engineConfig.authUser?.role || 'ADMIN';
  const allowedTabs = ROLE_ALLOWED_TABS[role] || ROLE_ALLOWED_TABS.ADMIN;

  const filteredSections = sections
    .map((sec) => ({
      ...sec,
      items: sec.items.filter((item) => allowedTabs.includes(item.id)),
    }))
    .filter((sec) => sec.items.length > 0);

  return (
    <aside className="hidden lg:flex w-[252px] shrink-0 flex-col bg-[#F5F6F8] dark:bg-[#0B0D13] border-r border-slate-200/80 dark:border-white/[0.07] sticky top-0 h-screen select-none">
      {/* Brand & Active Tenant */}
      <div className="h-16 px-4 flex items-center gap-3">
        <div className="w-8 h-8 rounded-lg bg-[#111827] dark:bg-white text-white dark:text-[#111827] flex items-center justify-center font-bold text-xs tracking-tight shrink-0 shadow-sm">
          LE
        </div>
        <div className="min-w-0 flex-1">
          <div className="text-[13px] font-semibold text-[#0F172A] dark:text-white leading-tight truncate">
            {companyName}
          </div>
          <div className="flex items-center gap-1.5 mt-0.5">
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
            <span className="text-[10px] font-mono text-slate-500 dark:text-slate-400 truncate">
              CORE API · {engineConfig.companyId.slice(-6)}
            </span>
          </div>
        </div>
      </div>

      {/* Grouped Mercury / Linear Inset-Card Navigation */}
      <nav className="flex-1 px-3 py-2 space-y-6 overflow-y-auto">
        {filteredSections.map((sec) => (
          <div key={sec.title}>
            <div className="px-2.5 mb-2 text-[10px] font-semibold uppercase tracking-[0.09em] text-slate-400 dark:text-slate-500">
              {sec.title}
            </div>
            <div className="space-y-1">
              {sec.items.map((item) => {
                const active = activeTab === item.id;
                const Icon = item.icon;
                return (
                  <button
                    key={item.id}
                    onClick={() => onSelectTab(item.id)}
                    className={`w-full flex items-center justify-between gap-2 px-3 py-2 rounded-lg text-[13px] transition-all duration-150 ${
                      active
                        ? 'bg-white dark:bg-[#151822] text-[#0F172A] dark:text-white font-semibold shadow-[0_1px_2px_rgba(15,23,42,0.06)] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.08]'
                        : 'text-slate-600 dark:text-slate-400 hover:bg-black/[0.035] dark:hover:bg-white/[0.04] hover:text-[#0F172A] dark:hover:text-slate-200 font-medium'
                    }`}
                  >
                    <span className="flex items-center gap-2.5 min-w-0">
                      <Icon
                        className={`w-4 h-4 shrink-0 ${
                          active
                            ? 'text-[#2563EB] dark:text-blue-400'
                            : 'text-slate-400 dark:text-slate-500'
                        }`}
                      />
                      <span className="truncate">{item.label}</span>
                    </span>
                    {item.badge !== undefined && (
                      <span className="px-1.5 py-0.5 rounded-md text-[10px] font-mono font-semibold bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 tabular-nums">
                        {item.badge}
                      </span>
                    )}
                  </button>
                );
              })}
            </div>
          </div>
        ))}

        {/* Skeleton Crew Connected Applications */}
        <div>
          <div className="px-2.5 mb-2 text-[10px] font-semibold uppercase tracking-[0.09em] text-slate-400 dark:text-slate-500">
            Skeleton Apps
          </div>
          <div className="space-y-1">
            <a
              href="/bnpl/"
              className="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-lg text-[13px] font-medium text-slate-600 dark:text-slate-400 hover:bg-black/[0.035] dark:hover:bg-white/[0.04] hover:text-[#0F172A] dark:hover:text-slate-200 transition-all"
            >
              <span className="truncate">App 1 · KiraPay BNPL</span>
              <ExternalLink className="w-3.5 h-3.5 opacity-60 shrink-0" />
            </a>
            <a
              href="/vcc/"
              className="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-lg text-[13px] font-medium text-slate-600 dark:text-slate-400 hover:bg-black/[0.035] dark:hover:bg-white/[0.04] hover:text-[#0F172A] dark:hover:text-slate-200 transition-all"
            >
              <span className="truncate">App 2 · VaultCard VCC</span>
              <ExternalLink className="w-3.5 h-3.5 opacity-60 shrink-0" />
            </a>
          </div>
        </div>
      </nav>

      {/* Footer: Mode Switcher + Signed-In User + Quick Links */}
      <div className="p-3 space-y-3 border-t border-slate-200/80 dark:border-white/[0.07]">
        {engineConfig.authUser && (
          <div className="px-2.5 py-2 rounded-lg bg-white dark:bg-[#151822] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07] flex items-center justify-between gap-2">
            <div className="min-w-0">
              <div className="flex items-center gap-1.5">
                <span className="text-xs font-semibold text-[#0F172A] dark:text-white truncate">
                  {engineConfig.authUser.name}
                </span>
                <span className="px-1.5 py-0.5 rounded bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 font-mono text-[9px] font-semibold shrink-0">
                  {engineConfig.authUser.role}
                </span>
              </div>
              <div className="text-[10px] font-mono text-slate-400 truncate mt-0.5">
                {engineConfig.authUser.email}
              </div>
            </div>
            <button
              onClick={onLogout}
              title="Sign out"
              className="p-1.5 rounded-md text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30 transition-colors shrink-0"
            >
              <LogOut className="w-3.5 h-3.5" />
            </button>
          </div>
        )}

        <div className="flex items-center justify-between px-1 text-[11px] text-slate-500">
          <a
            href={`${engineConfig.baseUrl.replace(/\/$/, '')}/docs`}
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1 hover:text-[#0F172A] dark:hover:text-slate-200 transition-colors"
          >
            API Docs
            <ExternalLink className="w-3 h-3" />
          </a>
          <button
            onClick={onOpenLanding}
            className="inline-flex items-center gap-1 hover:text-[#0F172A] dark:hover:text-slate-200 transition-colors"
          >
            Homepage
            <ExternalLink className="w-3 h-3" />
          </button>
        </div>
      </div>
    </aside>
  );
};
