import React from 'react';
import {
  ExternalLink,
  Landmark,
  Layers,
  LayoutDashboard,
  RefreshCw,
  Settings,
  ShieldAlert,
  Wallet,
} from 'lucide-react';
import { EngineConfig } from '../types/lending';

export type ConsoleTabId =
  | 'dashboard'
  | 'loans'
  | 'collections'
  | 'accounting'
  | 'products'
  | 'settings';

interface ConsoleSidebarProps {
  activeTab: ConsoleTabId;
  onSelectTab: (tab: ConsoleTabId) => void;
  engineConfig: EngineConfig;
  companyName: string;
  onChangeEngineMode: (mode: 'SANDBOX' | 'LIVE_API') => void;
  overdueCount: number;
  openCasesCount: number;
  onResetSandbox: () => void;
  onOpenLanding: () => void;
}

export const ConsoleSidebar: React.FC<ConsoleSidebarProps> = ({
  activeTab,
  onSelectTab,
  engineConfig,
  companyName,
  onChangeEngineMode,
  overdueCount,
  openCasesCount,
  onResetSandbox,
  onOpenLanding,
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
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                engineConfig.mode === 'LIVE_API' ? 'bg-emerald-500' : 'bg-[#2563EB]'
              }`}
            />
            <span className="text-[10px] font-mono text-slate-500 dark:text-slate-400 truncate">
              {engineConfig.mode === 'LIVE_API' ? 'LIVE CORE' : 'SANDBOX'} ·{' '}
              {engineConfig.companyId.slice(-6)}
            </span>
          </div>
        </div>
      </div>

      {/* Grouped Mercury / Linear Inset-Card Navigation */}
      <nav className="flex-1 px-3 py-2 space-y-6 overflow-y-auto">
        {sections.map((sec) => (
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
      </nav>

      {/* Footer: Mode Switcher + Signed-In User + Quick Links */}
      <div className="p-3 space-y-3 border-t border-slate-200/80 dark:border-white/[0.07]">
        {engineConfig.authUser && (
          <div className="px-2.5 py-2 rounded-lg bg-white dark:bg-[#151822] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.07] flex items-center justify-between gap-2">
            <div className="min-w-0">
              <div className="text-xs font-semibold text-[#0F172A] dark:text-white truncate">
                {engineConfig.authUser.name}
              </div>
              <div className="text-[10px] font-mono text-slate-400 truncate">
                {engineConfig.authUser.email}
              </div>
            </div>
            <span className="px-1.5 py-0.5 rounded bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 font-mono text-[9px] font-semibold shrink-0">
              {engineConfig.authUser.role}
            </span>
          </div>
        )}

        <div className="grid grid-cols-2 p-0.5 rounded-lg bg-slate-200/70 dark:bg-[#141720] text-[11px] font-medium">
          <button
            onClick={() => onChangeEngineMode('SANDBOX')}
            className={`py-1.5 rounded-md text-center transition-all ${
              engineConfig.mode === 'SANDBOX'
                ? 'bg-white dark:bg-[#1F2433] text-[#0F172A] dark:text-white font-semibold shadow-sm'
                : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-300'
            }`}
          >
            Sandbox
          </button>
          <button
            onClick={() => onChangeEngineMode('LIVE_API')}
            className={`py-1.5 rounded-md text-center transition-all flex items-center justify-center gap-1.5 ${
              engineConfig.mode === 'LIVE_API'
                ? 'bg-white dark:bg-[#1F2433] text-emerald-700 dark:text-emerald-400 font-semibold shadow-sm'
                : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-300'
            }`}
          >
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                engineConfig.mode === 'LIVE_API' ? 'bg-emerald-500' : 'bg-slate-400'
              }`}
            />
            Live Core
          </button>
        </div>

        <div className="flex items-center justify-between px-1 text-[11px] text-slate-500">
          <button
            onClick={onResetSandbox}
            className="inline-flex items-center gap-1 hover:text-[#0F172A] dark:hover:text-slate-200 transition-colors"
          >
            <RefreshCw className="w-3 h-3" />
            Reset Seed
          </button>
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
