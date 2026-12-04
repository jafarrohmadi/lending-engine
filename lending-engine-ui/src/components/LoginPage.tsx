import React, { useState } from 'react';
import { ArrowRight, ExternalLink, Lock } from 'lucide-react';

interface LoginPageProps {
  onLogin: (email: string, password: string) => Promise<string | null>;
  onOpenLanding: () => void;
}

const DEFAULT_EMAIL = 'admin' + '@' + 'crediq.id';

export const LoginPage: React.FC<LoginPageProps> = ({
  onLogin,
  onOpenLanding,
}) => {
  const [email, setEmail] = useState(DEFAULT_EMAIL);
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
      <div className="max-w-sm w-full mx-auto flex items-center justify-between">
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

      {/* Centered Single Sign-In Card */}
      <div className="max-w-sm w-full mx-auto my-8">
        <div className="rounded-xl bg-white dark:bg-[#11131A] border border-[#E5E7EB] dark:border-[#1E2230] p-6 sm:p-7 space-y-5 shadow-sm">
          <div className="space-y-1">
            <h1 className="text-lg font-semibold tracking-tight text-[#0F172A] dark:text-white">
              Sign in
            </h1>
            <p className="text-xs text-slate-500">
              Manage team roles &amp; RBAC access inside Settings after sign in.
            </p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-3.5 text-xs">
            <div>
              <label className="block text-[11px] font-medium text-slate-600 dark:text-slate-300 mb-1">
                Email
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
                Passcode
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
              <span>{loading ? 'Signing in...' : 'Sign In'}</span>
              <ArrowRight className="w-3.5 h-3.5" />
            </button>
          </form>
        </div>
      </div>

      {/* Footer */}
      <div className="max-w-sm w-full mx-auto text-center text-[11px] text-slate-400 font-mono">
        LendingEngine · JWT + RBAC
      </div>
    </div>
  );
};
