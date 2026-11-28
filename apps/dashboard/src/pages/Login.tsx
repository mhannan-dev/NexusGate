import { useState, type FormEvent } from "react";
import { ArrowRight, Eye, EyeOff, KeyRound, LockKeyhole, Network, ShieldCheck } from "lucide-react";
import { Link, useNavigate } from "react-router";
import { AuthApiError, AuthNetworkError, AuthResponseError, loadCurrentUser, login } from "../api/auth";
import { useApp } from "../state/app";

function Logo() {
  return (
    <div className="flex items-center gap-2.5">
      <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
        <rect width="32" height="32" rx="9" fill="#2878d0" />
        <path d="M9 22V10l7 7 7-7v12" fill="none" stroke="#fff" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      <span className="text-base font-semibold tracking-tight text-white">NexusGate</span>
    </div>
  );
}

export function Login() {
  const [passwordVisible, setPasswordVisible] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { showToast, storeAccessToken, setAuthenticatedUser, enterPreviewMode, clearSession, expireSession } = useApp();
  const navigate = useNavigate();

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const formData = new FormData(event.currentTarget);
    const email = String(formData.get("email") ?? "").trim();
    const password = String(formData.get("password") ?? "");

    setIsSubmitting(true);
    try {
      const { accessToken, expiresInSeconds } = await login(email, password);
      storeAccessToken(accessToken, expiresInSeconds);

      const user = await loadCurrentUser(accessToken);
      setAuthenticatedUser(user);
      navigate("/dashboard", { replace: true });
    } catch (error) {
      if (error instanceof AuthApiError && error.endpoint === "me" && error.status === 401) {
        expireSession();
        return;
      }

      clearSession();

      if (error instanceof AuthNetworkError || (error instanceof AuthApiError && error.status === 502)) {
        showToast("Unable to reach the control plane. Check that it is running and try again.", "error");
      } else if (error instanceof AuthApiError && error.endpoint === "login") {
        switch (error.code) {
          case "invalid_credentials":
            showToast("Invalid email or password.", "error");
            break;
          case "account_disabled":
            showToast("This account is disabled. Contact an administrator.", "error");
            break;
          case "invalid_request":
            showToast("Check your email and password, then try again.", "warning");
            break;
          default:
            showToast(error.message || "Sign-in failed. Please try again.", "error");
        }
      } else if (error instanceof AuthApiError && error.endpoint === "me") {
        showToast("Sign-in succeeded, but the control plane could not load your account. Please sign in again.", "error");
      } else if (error instanceof AuthResponseError) {
        showToast(error.message, "error");
      } else if (error instanceof AuthApiError) {
        showToast(error.message || "Sign-in failed. Please try again.", "error");
      } else {
        showToast("An unexpected error occurred while signing in.", "error");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <main className="grid min-h-screen bg-white text-slate-900 lg:grid-cols-2">
      <section className="relative hidden min-h-screen overflow-hidden bg-[#101a2b] px-12 py-10 text-white lg:flex lg:flex-col xl:px-20">
        <div className="pointer-events-none absolute inset-0 opacity-20 [background-image:linear-gradient(rgba(255,255,255,.07)_1px,transparent_1px),linear-gradient(90deg,rgba(255,255,255,.07)_1px,transparent_1px)] [background-size:48px_48px]" />
        <div className="pointer-events-none absolute -right-36 top-1/4 size-[440px] rounded-full border border-blue-300/10" />
        <div className="pointer-events-none absolute -right-20 top-[30%] size-[320px] rounded-full border border-blue-300/10" />

        <div className="relative">
          <Logo />
        </div>

        <div className="relative my-auto max-w-xl py-20">
          <span className="inline-flex items-center gap-2 rounded-full border border-blue-300/20 bg-blue-300/10 px-3 py-1.5 text-xs font-medium tracking-wide text-blue-100">
            <span className="size-1.5 rounded-full bg-emerald-400" />
            API GATEWAY MANAGEMENT BACKEND
          </span>
          <h1 className="mt-8 text-4xl leading-tight font-semibold tracking-tight xl:text-5xl">
            Your APIs,
            <br />
            <span className="text-blue-300">under control.</span>
          </h1>
          <p className="mt-5 max-w-md text-base leading-7 text-slate-300">
            A clear view of your routes, services, and gateway configuration—all in one place.
          </p>

          <div className="mt-12 grid max-w-lg grid-cols-3 gap-3">
            {[
              { icon: Network, label: "Routes" },
              { icon: ShieldCheck, label: "Policies" },
              { icon: KeyRound, label: "API keys" },
            ].map(({ icon: Icon, label }) => (
              <div key={label} className="flex items-center gap-2 rounded-xl border border-white/10 bg-white/[0.04] px-3 py-3 text-sm text-slate-200">
                <Icon size={16} className="text-blue-300" aria-hidden />
                {label}
              </div>
            ))}
          </div>
        </div>

        <p className="relative text-xs text-slate-400">NexusGate · Self-hosted API gateway</p>
      </section>

      <section className="flex min-h-screen items-center justify-center px-5 py-12 sm:px-8">
        <div className="w-full max-w-[420px]">
          <div className="mb-10 lg:hidden">
            <div className="inline-flex rounded-xl bg-[#101a2b] p-2">
              <Logo />
            </div>
          </div>

          <div className="mb-8">
            <div className="mb-5 grid size-11 place-items-center rounded-xl bg-blue-50 text-blue-700">
              <LockKeyhole size={21} aria-hidden />
            </div>
            <h2 className="text-2xl font-semibold tracking-tight">Welcome back</h2>
            <p className="mt-2 text-sm leading-6 text-slate-500">Sign in to manage your NexusGate workspace.</p>
          </div>

          <form className="space-y-5" onSubmit={handleSubmit}>
            <label className="block">
              <span className="mb-2 block text-sm font-medium text-slate-700">Email address</span>
              <input
                type="email"
                name="email"
                autoComplete="username"
                placeholder="you@company.com"
                required
                className="h-11 w-full rounded-lg border border-slate-300 bg-white px-3.5 text-sm text-slate-900 outline-none transition placeholder:text-slate-400 focus:border-blue-600 focus:ring-4 focus:ring-blue-600/10"
              />
            </label>

            <label className="block">
              <span className="mb-2 block text-sm font-medium text-slate-700">Password</span>
              <span className="relative block">
                <input
                  type={passwordVisible ? "text" : "password"}
                  name="password"
                  autoComplete="current-password"
                  placeholder="Enter your password"
                  required
                  className="h-11 w-full rounded-lg border border-slate-300 bg-white px-3.5 pr-11 text-sm text-slate-900 outline-none transition placeholder:text-slate-400 focus:border-blue-600 focus:ring-4 focus:ring-blue-600/10"
                />
                <button
                  type="button"
                  onClick={() => setPasswordVisible((visible) => !visible)}
                  aria-label={passwordVisible ? "Hide password" : "Show password"}
                  className="absolute inset-y-0 right-0 grid w-11 place-items-center text-slate-500 hover:text-slate-800"
                >
                  {passwordVisible ? <EyeOff size={17} aria-hidden /> : <Eye size={17} aria-hidden />}
                </button>
              </span>
            </label>

            <button
              type="submit"
              disabled={isSubmitting}
              className="flex h-11 w-full items-center justify-center gap-2 rounded-lg bg-blue-700 px-4 text-sm font-semibold text-white transition hover:bg-blue-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
            >
              {isSubmitting ? "Signing in..." : "Sign in"}
              {!isSubmitting && <ArrowRight size={16} aria-hidden />}
            </button>
          </form>

          <div className="mt-8 border-t border-slate-200 pt-6 text-center">
            <p className="text-sm text-slate-500">Just exploring?</p>
            <Link
              to="/dashboard"
              onClick={enterPreviewMode}
              className="mt-2 inline-flex items-center gap-1.5 text-sm font-semibold text-blue-700 hover:text-blue-800"
            >
              Open dashboard preview <ArrowRight size={15} aria-hidden />
            </Link>
          </div>
          <p className="mt-10 text-center text-xs text-slate-400">Early development · Demo data only</p>
        </div>
      </section>
    </main>
  );
}
