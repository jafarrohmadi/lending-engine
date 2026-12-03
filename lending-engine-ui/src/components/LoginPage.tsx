import React, { useState } from 'react';
import { ArrowRight, ExternalLink, Lock, ShieldCheck } from 'lucide-react';
import { AuthUser } from '../types/lending';

interface LoginPageProps {
  onLogin: (email: string, password: string) => Promise<string | null>;
  onOpenLanding: () => void;
}

const DOMAIN = 'lending.example.com';

const DEMO_ROLES: Array<{
  role: AuthUser['role'];
  handle: string;
  label: string;
  scope: string;
}> = [
  { role: 'ADMIN', handle: 'admin', label: 'Admin', scope: 'Full access' },
  { role: 'OPS', handle: 'ops', label: 'Loan Ops', scope: 'Disburse & payments' },
  { role: 'RISK', handle: 'risk', label: 'Credit Risk', scope: 'Freeze, write-off & collections' },
  { role: 'AUDITOR', handle: 'auditor', label: 'Auditor', scope: 'Read-only (GET)' },
];

export const LoginPage: React.FC<LoginPageProps> = ({
  onLogin,
  onOpenLanding,
}) => {
  const [email, setEmail] = useState(`admin@${DOMAIN}`);
  const [password, setPassword] = useState('lending123');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setLoading(true);
    const err = await onLogin(email.trim(), password);
    setLoading(false);
    if (err) setError(err);
  };

  return (
    <div className="min-h-[100dvh] bg-[#F7F8FA] dark:bg-[#090A0F] text-[#0F172A] dark:text-slate-100 flex flex-col justify-between px-4 py-8">
      {/* Top minimal brand bar */}
      <div className="max-w-md w-full mx-auto flex items-center justify-between">
        <div className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-lg bg-[#111827] dark:bg-white text-white dark:text-[#111827] flex items-center justify-center font-bold text-xs tracking-tight">
            LE
          </div>
          <span className="font-semibold text-sm tracking-tight">LendingEngine</span>
        </div>
        <button
          onClick={onOpenLanding}
          className="inline-flex items-center gap-1 text-xs font-medium text-slate-500 hover:text-[#0F172A] dark:hover:text-white transition-colors"
        >
          Homepage
          <ExternalLink className="w-3 h-3" />
        </button>
      </div>

      {/* Centered Double-Bezel Auth Card */}
      <div className="max-w-md w-full mx-auto my-8">
        <div className="p-1.5 rounded-[20px] bg-slate-900/[0.035] dark:bg-white/[0.04] ring-1 ring-slate-900/[0.07] dark:ring-white/[0.08]">
          <div className="rounded-[14px] bg-white dark:bg-[#11131A] ring-1 ring-slate-900/[0.05] dark:ring-white/[0.06] p-6 sm:p-7 space-y-6 shadow-[0_16px_40px_-14px_rgba(15,23,42,0.1)]">
            <div className="space-y-1.5">
              <div className="inline-flex items-center gap-1.5 text-[11px] font-mono text-[#2563EB] dark:text-blue-400 font-medium">
                <ShieldCheck className="w-3.5 h-3.5" />
                <span>JWT Authentication · RBAC Protected</span>
              </div>
              <h1 className="text-xl font-semibold tracking-tight text-[#0F172A] dark:text-white">
                Sign in to Operations Console
              </h1>
              <p className="text-xs text-slate-500">
                Authenticate against <code className="font-mono">lending-engine-core</code> with your operator credentials.
              </p>
            </div>

            {/* Quick Role Selector */}
            <div className="space-y-2">
              <div className="text-[11px] font-medium text-slate-500">
                Operator role presets (RBAC)
              </div>
              <div className="grid grid-cols-2 gap-2">
                {DEMO_ROLES.map((r) => {
                  const targetEmail = `${r.handle}@${DOMAIN}`;
                  const selected = email === targetEmail;
                  return (
                    <button
                      type="button"
                      key={r.role}
                      onClick={() => {
                        setEmail(targetEmail);
                        setPassword('lending123');
                        setError(null);
                      }}
                      className={`p-2.5 rounded-lg border text-left transition-all ${
                        selected
                          ? 'border-[#111827] dark:border-[#2563EB] bg-[#F7F8FA] dark:bg-[#151822]'
                          : 'border-[#E5E7EB] dark:border-[#1E2230] hover:bg-[#F9FAFB] dark:hover:bg-[#151822]/60'
                      }`}
                    >
                      <div className="flex items-center justify-between">
                        <span className="text-xs font-semibold text-[#0F172A] dark:text-white">
                          {r.label}
                        </span>
                        <span className="font-mono text-[9px] font-semibold px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#1E2230] text-slate-600 dark:text-slate-300">
                          {r.role}
                        </span>
                      </div>
                      <div className="text-[10px] text-slate-500 mt-0.5 truncate">{r.scope}</div>
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Credentials Form */}
            <form onSubmit={handleSubmit} className="space-y-3.5 text-xs">
              <div>
                <label className="block text-[11px] font-medium text-slate-600 dark:text-slate-300 mb-1">
                  Operator Email
                </label>
                <input
                  type="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full h-9 px-3 rounded-lg border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono text-xs focus:outline-none focus:bg-white dark:focus:bg-[#181B25] focus:border-[#2563EB]"
                />
              </div>

              <div>
                <label className="block text-[11px] font-medium text-slate-600 dark:text-slate-300 mb-1">
                  Access Passcode
                </label>
                <div className="relative">
                  <Lock className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                  <input
                    type="password"
                    required
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    className="w-full h-9 pl-9 pr-3 rounded-lg border border-[#E5E7EB] dark:border-[#1E2230] bg-[#F7F8FA] dark:bg-[#151822] font-mono text-xs focus:outline-none focus:bg-white dark:focus:bg-[#181B25] focus:border-[#2563EB]"
                  />
                </div>
              </div>

              {error && (
                <div className="p-2.5 rounded-lg bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-500/30 text-rose-700 dark:text-rose-300 text-xs">
                  {error}
                </div>
              )}

              <button
                type="submit"
                disabled={loading}
                className="w-full h-10 rounded-lg bg-[#111827] hover:bg-[#1F2937] dark:bg-white dark:hover:bg-slate-200 text-white dark:text-[#111827] font-medium text-xs inline-flex items-center justify-center gap-2 transition-all disabled:opacity-50"
              >
                <span>{loading ? 'Authenticating...' : 'Sign In'}</span>
                <ArrowRight className="w-3.5 h-3.5" />
              </button>
            </form>
          </div>
        </div>
      </div>

      {/* Footer */}
      <div className="max-w-md w-full mx-auto text-center text-[11px] text-slate-400 font-mono">
        lending-engine-core · HS256 JWT · Multi-Tenant RBAC
      </div>
    </div>
  );
};
