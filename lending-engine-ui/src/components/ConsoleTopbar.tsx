import React from 'react';
import { Calendar, Eye, Moon, Plus, Search, ShieldAlert, Sun } from 'lucide-react';
import { AuthUser } from '../types/lending';
import { ConsoleTabId } from './ConsoleSidebar';

interface ConsoleTopbarProps {
  activeTab: ConsoleTabId;
  selectedAccountNumber?: string | null;
  businessDate: string;
  userRole?: AuthUser['role'];
  searchQuery: string;
  onSearchChange: (q: string) => void;
  onAdvanceTime: (days: number) => void;
  onOpenNewAccount: () => void;
  darkMode: boolean;
  onToggleDark: () => void;
}

const TAB_TITLES: Record<ConsoleTabId, string> = {
  dashboard: 'Dashboard',
  loans: 'Loans & Servicing',
  collections: 'Collections',
  accounting: 'Accounting & Funding',
  products: 'Products',
  settings: 'Settings & API',
};

export const ConsoleTopbar: React.FC<ConsoleTopbarProps> = ({
  activeTab,
  selectedAccountNumber,
  businessDate,
  userRole,
  searchQuery,
  onSearchChange,
  onAdvanceTime,
  onOpenNewAccount,
  darkMode,
  onToggleDark,
}) => {
  const canOperate = !userRole || userRole === 'ADMIN' || userRole === 'OPS';
  return (
    <header className="sticky top-0 z-30 h-16 bg-white/85 dark:bg-[#0D0F16]/85 backdrop-blur-xl border-b border-slate-200/80 dark:border-white/[0.07] px-4 sm:px-6 flex items-center justify-between gap-4">
      {/* Left: Breadcrumb + Command Search */}
      <div className="flex items-center gap-5 min-w-0">
        <div className="flex items-center gap-2 text-sm whitespace-nowrap">
          <span className="font-semibold tracking-tight text-[#0F172A] dark:text-white">
            {TAB_TITLES[activeTab]}
          </span>
          {selectedAccountNumber && (
            <>
              <span className="text-slate-300 dark:text-slate-700">/</span>
              <span className="px-2 py-0.5 rounded-md bg-blue-50 dark:bg-blue-500/15 font-mono text-xs text-[#2563EB] dark:text-blue-400 font-medium">
                {selectedAccountNumber}
              </span>
            </>
          )}
        </div>

        <div className="relative hidden md:block w-72">
          <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="Search loans, borrowers, or IDs..."
            className="w-full h-9 pl-9 pr-12 rounded-lg bg-[#F5F6F8] dark:bg-[#141720] ring-1 ring-slate-900/[0.06] dark:ring-white/[0.08] text-xs text-[#0F172A] dark:text-slate-200 placeholder:text-slate-400 focus:outline-none focus:bg-white dark:focus:bg-[#181B25] focus:ring-2 focus:ring-[#2563EB]/40 transition-all"
          />
          <kbd className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 px-1.5 py-0.5 rounded bg-white dark:bg-[#1E2230] ring-1 ring-slate-900/[0.08] dark:ring-white/10 font-mono text-[10px] text-slate-400">
            ⌘K
          </kbd>
        </div>
      </div>

      {/* Right: EOD Time-Travel Pill + Role-Gated Primary Action + Theme */}
      <div className="flex items-center gap-2.5 shrink-0">
        <div className="inline-flex items-center rounded-lg bg-[#F5F6F8] dark:bg-[#141720] ring-1 ring-slate-900/[0.07] dark:ring-white/[0.08] divide-x divide-slate-200/80 dark:divide-white/[0.07] text-[11px] overflow-hidden">
          <div className="flex items-center gap-1.5 px-3 h-9 text-slate-700 dark:text-slate-300 font-mono font-medium">
            <Calendar className="w-3.5 h-3.5 text-slate-400" />
            <span>{businessDate}</span>
          </div>
          {canOperate &&
            [1, 7, 30].map((d) => (
              <button
                key={d}
                onClick={() => onAdvanceTime(d)}
                title={`Advance business date +${d}d & run EOD batch`}
                className="px-2.5 h-9 font-mono font-medium text-slate-600 dark:text-slate-400 hover:bg-white dark:hover:bg-[#1E2230] hover:text-[#0F172A] dark:hover:text-white transition-colors"
              >
                +{d}d
              </button>
            ))}
        </div>

        {canOperate ? (
          <button
            onClick={onOpenNewAccount}
            className="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-lg bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] text-xs font-medium shadow-sm transition-all active:scale-[0.98]"
          >
            <Plus className="w-3.5 h-3.5" />
            <span className="hidden sm:inline">Originate Loan</span>
          </button>
        ) : userRole === 'RISK' ? (
          <span className="inline-flex items-center gap-1.5 h-9 px-3 rounded-lg bg-amber-50 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/30 text-amber-800 dark:text-amber-300 text-xs font-mono font-semibold">
            <ShieldAlert className="w-3.5 h-3.5" />
            <span>RISK</span>
          </span>
        ) : (
          <span className="inline-flex items-center gap-1.5 h-9 px-3 rounded-lg bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 text-xs font-mono font-semibold">
            <Eye className="w-3.5 h-3.5" />
            <span>READ-ONLY</span>
          </span>
        )}

        <button
          onClick={onToggleDark}
          className="w-9 h-9 rounded-lg ring-1 ring-slate-900/[0.07] dark:ring-white/[0.08] bg-white dark:bg-[#141720] hover:bg-[#F5F6F8] dark:hover:bg-[#1C202E] flex items-center justify-center text-slate-500 dark:text-slate-400 transition-colors"
          aria-label="Toggle theme"
        >
          {darkMode ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
        </button>
      </div>
    </header>
  );
};
