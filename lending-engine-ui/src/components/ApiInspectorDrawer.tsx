import React from 'react';
import { Globe, Server, Terminal, Trash2, X } from 'lucide-react';
import { ApiLogEntry, EngineConfig } from '../types/lending';

interface ApiInspectorDrawerProps {
  open: boolean;
  onClose: () => void;
  config: EngineConfig;
  onChangeConfig: (cfg: EngineConfig) => void;
  logs: ApiLogEntry[];
  onClearLogs: () => void;
}

export const ApiInspectorDrawer: React.FC<ApiInspectorDrawerProps> = ({
  open,
  onClose,
  config,
  onChangeConfig,
  logs,
  onClearLogs,
}) => {
  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-slate-900/45 backdrop-blur-xs">
      <div className="w-full max-w-xl h-full bg-white dark:bg-[#111827] border-l border-slate-200 dark:border-slate-800 shadow-2xl flex flex-col">
        {/* Header */}
        <div className="px-5 py-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between bg-[#F8FAFC] dark:bg-slate-900/80">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-xl bg-[#EFF6FF] dark:bg-[#1D4ED8]/20 text-[#1D4ED8] dark:text-blue-300 flex items-center justify-center">
              <Terminal className="w-4 h-4" />
            </div>
            <div>
              <h3 className="text-sm font-extrabold">lending-engine-core API Inspector</h3>
              <p className="text-[11px] text-slate-500">
                Switch between Sandbox Engine &amp; Live REST Backend
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="w-8 h-8 rounded-lg border border-slate-200 dark:border-slate-700 flex items-center justify-center text-slate-500 hover:text-slate-900 dark:hover:text-white"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Mode Config */}
        <div className="p-5 border-b border-slate-200 dark:border-slate-800 space-y-3.5">
          <div className="grid grid-cols-2 gap-2 p-1 rounded-xl bg-slate-100 dark:bg-slate-800">
            <button
              onClick={() => onChangeConfig({ ...config, mode: 'SANDBOX' })}
              className={`py-2 px-3 rounded-lg text-xs font-bold flex items-center justify-center gap-1.5 transition-all ${
                config.mode === 'SANDBOX'
                  ? 'bg-white dark:bg-slate-900 text-[#1D4ED8] shadow-sm'
                  : 'text-slate-500'
              }`}
            >
              <Server className="w-3.5 h-3.5" />
              Interactive Sandbox
            </button>
            <button
              onClick={() => onChangeConfig({ ...config, mode: 'LIVE_API' })}
              className={`py-2 px-3 rounded-lg text-xs font-bold flex items-center justify-center gap-1.5 transition-all ${
                config.mode === 'LIVE_API'
                  ? 'bg-white dark:bg-slate-900 text-emerald-600 shadow-sm'
                  : 'text-slate-500'
              }`}
            >
              <Globe className="w-3.5 h-3.5" />
              Live lending-engine-core API
            </button>
          </div>

          <div className="grid grid-cols-2 gap-2.5">
            <div>
              <label className="block text-[10px] font-bold uppercase text-slate-500 mb-1">
                Base URL
              </label>
              <input
                value={config.baseUrl}
                onChange={(e) => onChangeConfig({ ...config, baseUrl: e.target.value })}
                placeholder="http://localhost:8080"
                className="w-full px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono text-xs"
              />
            </div>
            <div>
              <label className="block text-[10px] font-bold uppercase text-slate-500 mb-1">
                X-Company-Id Header
              </label>
              <input
                value={config.companyId}
                onChange={(e) => onChangeConfig({ ...config, companyId: e.target.value })}
                className="w-full px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 font-mono text-xs"
              />
            </div>
          </div>

          {config.mode === 'LIVE_API' && (
            <p className="text-[11px] text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-500/10 border border-emerald-200 dark:border-emerald-500/30 rounded-xl px-3 py-2">
              Live mode forwards mutations to <code>{config.baseUrl}</code> with{' '}
              <code>X-Company-Id</code> &amp; auto-generated <code>X-Idempotency-Key</code>. If
              the server is unreachable, it safely falls back to local sandbox state.
            </p>
          )}
        </div>

        {/* Request Log Stream */}
        <div className="px-5 py-2.5 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between text-xs">
          <span className="font-bold text-slate-600 dark:text-slate-300">
            Request Stream ({logs.length})
          </span>
          {logs.length > 0 && (
            <button
              onClick={onClearLogs}
              className="inline-flex items-center gap-1 text-[11px] font-semibold text-slate-400 hover:text-rose-500"
            >
              <Trash2 className="w-3 h-3" />
              Clear
            </button>
          )}
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-3 font-mono text-[11px]">
          {logs.length === 0 ? (
            <div className="p-8 text-center font-sans text-xs text-slate-400">
              Perform any action (Disburse, Repayment, EOD Batch, Drawdown) to inspect the exact
              lending-engine-core REST request &amp; response here.
            </div>
          ) : (
            logs.map((log) => (
              <div
                key={log.id}
                className="p-3.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-[#F8FAFC] dark:bg-slate-900/70 space-y-2"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 min-w-0">
                    <span
                      className={`px-1.5 py-0.5 rounded font-bold text-[10px] ${
                        log.method === 'POST'
                          ? 'bg-[#EFF6FF] dark:bg-[#1D4ED8]/20 text-[#1D4ED8] dark:text-blue-300'
                          : log.method === 'PATCH'
                            ? 'bg-amber-100 dark:bg-amber-500/20 text-amber-700 dark:text-amber-300'
                            : 'bg-emerald-100 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-300'
                      }`}
                    >
                      {log.method}
                    </span>
                    <span className="truncate font-semibold text-slate-800 dark:text-slate-100">
                      {log.path}
                    </span>
                  </div>
                  <div className="flex items-center gap-2 shrink-0">
                    <span className="text-emerald-600 dark:text-emerald-400 font-bold">
                      {log.status}
                    </span>
                    <span className="text-slate-400">{log.durationMs}ms</span>
                  </div>
                </div>

                {log.idempotencyKey && (
                  <div className="text-[10px] text-slate-400 truncate">
                    X-Idempotency-Key: {log.idempotencyKey}
                  </div>
                )}

                <pre className="p-2.5 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto text-[10px] leading-relaxed">
                  {JSON.stringify(log.responsePreview, null, 2)}
                </pre>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
};
