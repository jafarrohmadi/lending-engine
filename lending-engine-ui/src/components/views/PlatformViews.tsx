import React, { useState } from 'react';
import { Building2, ExternalLink, Terminal, UserPlus, Webhook } from 'lucide-react';
import {
  ApiLogEntry,
  AuthUser,
  CompanyTenant,
  EngineConfig,
  WebhookSubscription,
} from '../../types/lending';

/* ==================== COMPANIES (TENANTS) VIEW ==================== */
interface CompaniesViewProps {
  companies: CompanyTenant[];
  engineConfig: EngineConfig;
  onSelectCompany: (companyId: string) => void;
  onCreateCompany: (name: string) => void;
}

export const CompaniesView: React.FC<CompaniesViewProps> = ({
  companies,
  engineConfig,
  onSelectCompany,
  onCreateCompany,
}) => {
  const [name, setName] = useState('');

  return (
    <div className="space-y-5">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
            Companies (Multi-Tenant)
          </h1>
          <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
            POST /api/v1/companies
          </span>
        </div>
        <p className="text-xs text-slate-500 mt-0.5">
          Onboard lending entities and switch active <code className="font-mono">X-Company-Id</code> tenant isolation context.
        </p>
      </div>

      <div className="grid lg:grid-cols-12 gap-5">
        <div className="lg:col-span-7 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden">
          <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center gap-2">
            <Building2 className="w-4 h-4 text-slate-400" />
            <h2 className="text-sm font-semibold">Registered Companies ({companies.length})</h2>
          </div>
          <div className="divide-y divide-slate-100 dark:divide-slate-800/80">
            {companies.map((c) => {
              const active = c.id === engineConfig.companyId;
              return (
                <div
                  key={c.id}
                  className="px-4 py-3 flex items-center justify-between gap-3 text-xs"
                >
                  <div>
                    <div className="font-semibold text-slate-900 dark:text-slate-100">{c.name}</div>
                    <div className="font-mono text-[11px] text-slate-400">{c.id}</div>
                  </div>
                  {active ? (
                    <span className="px-2 py-0.5 rounded font-mono text-[10px] font-semibold bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400">
                      ACTIVE TENANT
                    </span>
                  ) : (
                    <button
                      onClick={() => onSelectCompany(c.id)}
                      className="px-2.5 py-1 rounded-md border border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 font-medium text-slate-700 dark:text-slate-300"
                    >
                      Switch Context
                    </button>
                  )}
                </div>
              );
            })}
          </div>
        </div>

        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!name.trim()) return;
            onCreateCompany(name.trim());
            setName('');
          }}
          className="lg:col-span-5 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3.5 text-xs h-fit"
        >
          <h2 className="text-sm font-semibold">Onboard New Company</h2>
          <div>
            <label className="block text-[11px] font-medium text-slate-500 mb-1">
              Legal Entity / Tenant Name
            </label>
            <input
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. PT Multifinance Nusantara Tbk"
              className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900"
            />
          </div>
          <button
            type="submit"
            className="w-full h-8 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
          >
            Create Company &amp; Switch
          </button>
        </form>
      </div>
    </div>
  );
};

/* ==================== WEBHOOKS & API VIEW ==================== */
const WEBHOOK_EVENTS = [
  'loan.disbursed',
  'payment.recorded',
  'payment.reversed',
  'account.overdue',
  'account.written_off',
  'eod.completed',
];

interface WebhooksApiViewProps {
  webhooks: WebhookSubscription[];
  apiLogs: ApiLogEntry[];
  engineConfig: EngineConfig;
  healthStatus: 'idle' | 'checking' | 'ok' | 'error';
  onChangeEngineConfig: (cfg: EngineConfig) => void;
  onCheckCoreHealth: () => void;
  onSyncLiveCore: () => Promise<void>;
  onLogin: (email: string, password: string) => Promise<void>;
  onLogout: () => void;
  onRegisterOperator: (input: {
    name: string;
    email: string;
    passcode: string;
    role: AuthUser['role'];
  }) => Promise<void>;
  onRegisterWebhook: (url: string, events: string[]) => void;
  onClearApiLogs: () => void;
}

export const WebhooksApiView: React.FC<WebhooksApiViewProps> = ({
  webhooks,
  apiLogs,
  engineConfig,
  healthStatus,
  onChangeEngineConfig,
  onCheckCoreHealth,
  onSyncLiveCore,
  onLogin,
  onLogout,
  onRegisterOperator,
  onRegisterWebhook,
  onClearApiLogs,
}) => {
  const [url, setUrl] = useState('');
  const [loginEmail, setLoginEmail] = useState('admin@' + 'lending.example.com');
  const [loginPass, setLoginPass] = useState('lending123');
  const [loggingIn, setLoggingIn] = useState(false);
  const [opName, setOpName] = useState('');
  const [opEmail, setOpEmail] = useState('');
  const [opPasscode, setOpPasscode] = useState('');
  const [opRole, setOpRole] = useState<AuthUser['role']>('OPS');
  const [selectedEvents, setSelectedEvents] = useState<string[]>([
    'loan.disbursed',
    'payment.recorded',
    'account.overdue',
  ]);

  return (
    <div className="space-y-5">
      <div>
        <div className="flex items-center gap-2">
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
            Webhooks &amp; Core API
          </h1>
          <span className="font-mono text-[11px] px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">
            POST /api/v1/webhooks · GET /health
          </span>
        </div>
        <p className="text-xs text-slate-500 mt-0.5">
          Register transactional outbox webhook endpoints, test live core connectivity, and inspect REST requests.
        </p>
      </div>

      <div className="grid lg:grid-cols-12 gap-5">
        {/* Auth + Core Connection */}
        <div className="lg:col-span-5 space-y-5">
          {/* JWT Authentication & RBAC Card */}
          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3 text-xs">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold">Authentication (JWT &amp; RBAC)</h2>
              {engineConfig.authUser ? (
                <span className="px-2 py-0.5 rounded font-mono text-[10px] font-semibold bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400">
                  {engineConfig.authUser.role}
                </span>
              ) : (
                <span className="px-2 py-0.5 rounded font-mono text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-500">
                  NOT SIGNED IN
                </span>
              )}
            </div>

            {engineConfig.authUser ? (
              <div className="space-y-2.5">
                <div className="p-2.5 rounded-md bg-[#F7F8FA] dark:bg-[#151822] border border-[#E5E7EB] dark:border-[#1E2230]">
                  <div className="font-semibold text-[#0F172A] dark:text-white">
                    {engineConfig.authUser.name}
                  </div>
                  <div className="font-mono text-[10px] text-slate-500">
                    {engineConfig.authUser.email} · Bearer JWT active
                  </div>
                </div>
                <button
                  onClick={onLogout}
                  className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] text-xs font-medium text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30"
                >
                  Sign Out
                </button>
              </div>
            ) : (
              <form
                onSubmit={async (e) => {
                  e.preventDefault();
                  setLoggingIn(true);
                  await onLogin(loginEmail, loginPass);
                  setLoggingIn(false);
                }}
                className="space-y-2.5"
              >
                <input
                  type="email"
                  required
                  value={loginEmail}
                  onChange={(e) => setLoginEmail(e.target.value)}
                  placeholder="Email (admin / ops / risk / auditor)"
                  className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono text-xs"
                />
                <input
                  type="password"
                  required
                  value={loginPass}
                  onChange={(e) => setLoginPass(e.target.value)}
                  placeholder="Password"
                  className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono text-xs"
                />
                <button
                  type="submit"
                  disabled={loggingIn}
                  className="w-full h-8 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium disabled:opacity-50"
                >
                  {loggingIn ? 'Signing in...' : 'Sign In (POST /api/v1/auth/login)'}
                </button>
              </form>
            )}
          </div>

          <div className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3 text-xs">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold">Core Connection</h2>
              <span
                className={`text-[10px] font-mono px-2 py-0.5 rounded ${
                  healthStatus === 'ok'
                    ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400'
                    : healthStatus === 'error'
                    ? 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-400'
                    : 'bg-slate-100 dark:bg-slate-800 text-slate-500'
                }`}
              >
                {healthStatus === 'ok'
                  ? 'HEALTHY (200)'
                  : healthStatus === 'error'
                  ? 'UNREACHABLE'
                  : engineConfig.mode}
              </span>
            </div>
            <div>
              <label className="block text-[11px] font-medium text-slate-500 mb-1">
                Base URL (leave empty for same-origin Docker/Vite proxy)
              </label>
              <input
                value={engineConfig.baseUrl}
                onChange={(e) =>
                  onChangeEngineConfig({ ...engineConfig, baseUrl: e.target.value })
                }
                placeholder="(same-origin proxy)"
                className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900 font-mono text-xs"
              />
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <button
                onClick={onCheckCoreHealth}
                className="h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white text-xs font-medium"
              >
                Test GET /health
              </button>
              <button
                onClick={() => onSyncLiveCore()}
                className="h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] text-xs font-medium text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-[#181C27]"
              >
                Sync Live Data (GET)
              </button>
              <a
                href={`${engineConfig.baseUrl.replace(/\/$/, '')}/docs`}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 h-8 px-3 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] text-xs font-medium text-[#2563EB] dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-950/30"
              >
                Swagger UI (/docs)
                <ExternalLink className="w-3 h-3" />
              </a>
            </div>
          </div>

          {/* Admin-Only Operator User Registration */}
          {engineConfig.authUser?.role === 'ADMIN' && (
            <form
              onSubmit={async (e) => {
                e.preventDefault();
                if (!opName.trim() || !opEmail.trim() || !opPasscode.trim()) return;
                await onRegisterOperator({
                  name: opName.trim(),
                  email: opEmail.trim(),
                  passcode: opPasscode,
                  role: opRole,
                });
                setOpName('');
                setOpEmail('');
                setOpPasscode('');
              }}
              className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3 text-xs"
            >
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-1.5">
                  <UserPlus className="w-3.5 h-3.5 text-slate-400" />
                  <h2 className="text-sm font-semibold">Add Operator User</h2>
                </div>
                <span className="font-mono text-[10px] text-slate-400">ADMIN ONLY</span>
              </div>
              <div className="grid grid-cols-2 gap-2">
                <input
                  required
                  value={opName}
                  onChange={(e) => setOpName(e.target.value)}
                  placeholder="Full name"
                  className="h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822]"
                />
                <select
                  value={opRole}
                  onChange={(e) => setOpRole(e.target.value as AuthUser['role'])}
                  className="h-8 px-2 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                >
                  <option value="OPS">OPS</option>
                  <option value="RISK">RISK</option>
                  <option value="AUDITOR">AUDITOR</option>
                  <option value="ADMIN">ADMIN</option>
                </select>
              </div>
              <div className="grid grid-cols-2 gap-2">
                <input
                  type="email"
                  required
                  value={opEmail}
                  onChange={(e) => setOpEmail(e.target.value)}
                  placeholder={'operator' + '@' + 'company.example.com'}
                  className="h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                />
                <input
                  type="password"
                  required
                  value={opPasscode}
                  onChange={(e) => setOpPasscode(e.target.value)}
                  placeholder="Initial passcode"
                  className="h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono"
                />
              </div>
              <button
                type="submit"
                className="h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
              >
                Create Operator Account
              </button>
            </form>
          )}

          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (!url.trim() || selectedEvents.length === 0) return;
              onRegisterWebhook(url.trim(), selectedEvents);
              setUrl('');
            }}
            className="rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-5 space-y-3 text-xs"
          >
            <div className="flex items-center gap-1.5">
              <Webhook className="w-3.5 h-3.5 text-slate-400" />
              <h2 className="text-sm font-semibold">Register Webhook ({webhooks.length})</h2>
            </div>
            <input
              type="url"
              required
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              placeholder="https://api.yourapp.com/webhooks/lending"
              className="w-full h-8 px-2.5 rounded-md border border-[#E5E7EB] dark:border-[#1E2230] bg-slate-50 dark:bg-slate-900 font-mono text-xs"
            />
            <div className="flex flex-wrap gap-1.5">
              {WEBHOOK_EVENTS.map((ev) => {
                const checked = selectedEvents.includes(ev);
                return (
                  <button
                    type="button"
                    key={ev}
                    onClick={() =>
                      setSelectedEvents((prev) =>
                        checked ? prev.filter((x) => x !== ev) : [...prev, ev]
                      )
                    }
                    className={`px-2 py-1 rounded font-mono text-[10px] border transition-colors ${
                      checked
                        ? 'bg-slate-900 dark:bg-slate-100 text-white dark:text-slate-900 border-transparent'
                        : 'border-slate-200 dark:border-slate-700 text-slate-500'
                    }`}
                  >
                    {ev}
                  </button>
                );
              })}
            </div>
            <button
              type="submit"
              className="h-8 px-3 rounded-md bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:text-[#111827] text-white font-medium"
            >
              Register Endpoint
            </button>

            {webhooks.length > 0 && (
              <div className="divide-y divide-slate-100 dark:divide-slate-800 border-t border-slate-100 dark:border-slate-800 pt-2">
                {webhooks.map((wh) => (
                  <div key={wh.id} className="py-2">
                    <div className="font-mono text-slate-800 dark:text-slate-200 truncate">
                      {wh.url}
                    </div>
                    <div className="font-mono text-[10px] text-slate-400 mt-0.5">
                      {wh.events.join(' · ')}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </form>
        </div>

        {/* REST Logs */}
        <div className="lg:col-span-7 rounded-lg bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] overflow-hidden h-fit">
          <div className="px-4 py-3 border-b border-[#E5E7EB] dark:border-[#1E2230] flex items-center justify-between">
            <div className="flex items-center gap-2">
              <Terminal className="w-3.5 h-3.5 text-slate-400" />
              <h2 className="text-sm font-semibold">Recent REST Calls ({apiLogs.length})</h2>
            </div>
            {apiLogs.length > 0 && (
              <button
                onClick={onClearApiLogs}
                className="text-[11px] text-slate-500 hover:text-slate-900 dark:hover:text-slate-200"
              >
                Clear
              </button>
            )}
          </div>
          <div className="divide-y divide-slate-100 dark:divide-slate-800/80 max-h-[420px] overflow-y-auto">
            {apiLogs.map((log) => (
              <div
                key={log.id}
                className="px-4 py-2 flex items-center justify-between gap-3 text-xs font-mono"
              >
                <div className="flex items-center gap-2 min-w-0">
                  <span className="px-1.5 py-0.5 rounded text-[10px] font-semibold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300">
                    {log.method}
                  </span>
                  <span className="truncate text-slate-800 dark:text-slate-200">{log.path}</span>
                </div>
                <div className="flex items-center gap-3 shrink-0 text-[11px]">
                  <span className="text-emerald-600 dark:text-emerald-400">{log.status}</span>
                  <span className="text-slate-400">{log.durationMs}ms</span>
                </div>
              </div>
            ))}
            {apiLogs.length === 0 && (
              <div className="px-4 py-10 text-center text-xs text-slate-500">
                No API calls logged yet.
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
