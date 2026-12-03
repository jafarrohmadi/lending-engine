import React from 'react';
import { AccountStatus } from '../types/lending';

const STATUS_STYLES: Record<
  AccountStatus,
  { bg: string; text: string; dot: string; label: string }
> = {
  PENDING: {
    bg: 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700',
    text: 'text-slate-700 dark:text-slate-300',
    dot: 'bg-slate-400',
    label: 'PENDING',
  },
  ACTIVE: {
    bg: 'bg-emerald-50 dark:bg-emerald-500/15 border-emerald-200 dark:border-emerald-500/30',
    text: 'text-emerald-700 dark:text-emerald-300',
    dot: 'bg-emerald-500',
    label: 'ACTIVE',
  },
  OVERDUE: {
    bg: 'bg-amber-50 dark:bg-amber-500/15 border-amber-200 dark:border-amber-500/30',
    text: 'text-amber-700 dark:text-amber-300',
    dot: 'bg-amber-500',
    label: 'OVERDUE',
  },
  DEFAULT: {
    bg: 'bg-rose-50 dark:bg-rose-500/15 border-rose-200 dark:border-rose-500/30',
    text: 'text-rose-700 dark:text-rose-300',
    dot: 'bg-rose-500',
    label: 'DEFAULT',
  },
  FROZEN: {
    bg: 'bg-sky-50 dark:bg-sky-500/15 border-sky-200 dark:border-sky-500/30',
    text: 'text-sky-700 dark:text-sky-300',
    dot: 'bg-sky-500',
    label: 'FROZEN',
  },
  CLOSED: {
    bg: 'bg-[#EFF6FF] dark:bg-[#1D4ED8]/20 border-[#BFDBFE] dark:border-blue-500/30',
    text: 'text-[#1D4ED8] dark:text-blue-300',
    dot: 'bg-[#1D4ED8]',
    label: 'CLOSED',
  },
  WRITTEN_OFF: {
    bg: 'bg-zinc-100 dark:bg-zinc-800 border-zinc-300 dark:border-zinc-700',
    text: 'text-zinc-600 dark:text-zinc-400',
    dot: 'bg-zinc-500',
    label: 'WRITTEN OFF',
  },
};

export const StatusBadge: React.FC<{ status: AccountStatus }> = ({ status }) => {
  const s = STATUS_STYLES[status];
  return (
    <span
      className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-bold border tracking-wide ${s.bg} ${s.text}`}
    >
      <span className={`w-1.5 h-1.5 rounded-full ${s.dot}`} />
      {s.label}
    </span>
  );
};

const MAIN_STATES: AccountStatus[] = [
  'PENDING',
  'ACTIVE',
  'OVERDUE',
  'DEFAULT',
  'CLOSED',
];

export const StateMachineTrack: React.FC<{
  status: AccountStatus;
  daysPastDue: number;
}> = ({ status, daysPastDue }) => {
  const activeIdx = MAIN_STATES.indexOf(status);

  return (
    <div className="p-4 rounded-2xl bg-[#F8F9FC] dark:bg-slate-900/70 border border-slate-200/80 dark:border-slate-800">
      <div className="flex items-center justify-between mb-3">
        <span className="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
          Credit Lifecycle State Machine
        </span>
        <div className="flex items-center gap-2">
          {daysPastDue > 0 && (
            <span className="text-[11px] font-mono font-bold px-2 py-0.5 rounded-md bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300">
              DPD: {daysPastDue}d
            </span>
          )}
          {(status === 'FROZEN' || status === 'WRITTEN_OFF') && (
            <StatusBadge status={status} />
          )}
        </div>
      </div>

      <div className="grid grid-cols-5 gap-2">
        {MAIN_STATES.map((st, idx) => {
          const isCurrent = st === status;
          const isPassed = activeIdx > idx && status !== 'CLOSED';
          return (
            <div
              key={st}
              className={`relative px-2.5 py-2 rounded-xl border text-center transition-all ${
                isCurrent
                  ? 'bg-[#0F2942] dark:bg-[#1D4ED8] text-white border-[#0F2942] dark:border-[#1D4ED8] shadow-brand-glow font-bold'
                  : isPassed
                    ? 'bg-emerald-50 dark:bg-emerald-500/10 border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 font-semibold'
                    : 'bg-white dark:bg-slate-800/80 border-slate-200 dark:border-slate-700 text-slate-400 dark:text-slate-500 font-medium'
              }`}
            >
              <div className="text-[10px] font-mono tracking-tight truncate">{st}</div>
            </div>
          );
        })}
      </div>
    </div>
  );
};
