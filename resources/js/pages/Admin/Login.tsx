import { Form, Head } from '@inertiajs/react';
import { useState } from 'react';

export default function Login() {
    const [showPassword, setShowPassword] = useState(false);

    return (
        <div className="grid min-h-screen bg-canvas text-ink-950 lg:grid-cols-12">
            <Head title="Sign In — PISA Admin" />

            {/* Left Culinary Editorial Showcase Panel */}
            <aside className="relative hidden flex-col justify-between overflow-hidden bg-ink p-12 text-white lg:col-span-6 lg:flex xl:col-span-7">
                {/* Ambient warm honey glow */}
                <div className="pointer-events-none absolute -top-24 -right-24 h-96 w-96 rounded-full bg-honey/15 blur-3xl" />
                <div className="pointer-events-none absolute -bottom-32 -left-24 h-96 w-96 rounded-full bg-culinary/15 blur-3xl" />

                {/* Top Brand Mark */}
                <div className="relative z-10 flex items-center gap-3.5">
                    <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-honey text-lg font-bold text-ink-950 shadow-lg shadow-honey/20">
                        P
                    </div>
                    <div>
                        <p className="text-base font-bold tracking-tight text-white">PISA Studio</p>
                        <p className="text-xs text-zinc-400">Khmer Culinary Admin Console</p>
                    </div>
                </div>

                {/* Center Editorial Hero */}
                <div className="relative z-10 my-auto max-w-xl py-10">
                    <span className="inline-flex items-center gap-2 rounded-full bg-honey/15 px-3.5 py-1 text-xs font-semibold text-honey ring-1 ring-honey/30">
                        <span className="h-1.5 w-1.5 rounded-full bg-honey" />
                        Editorial Recipe Management
                    </span>

                    <h1 className="mt-5 text-4xl leading-tight font-bold tracking-tight text-white xl:text-5xl">
                        Curate authentic Khmer cuisine in one studio.
                    </h1>
                    <p className="mt-4 text-base leading-relaxed text-zinc-300">
                        Manage bilingual English &amp; Khmer recipes, ingredients, cooking steps,
                        user accounts, and community broadcasts connected directly to the PISA
                        mobile app.
                    </p>
                    <p className="mt-2 text-sm text-amber-200/80">
                        គ្រប់គ្រងមុខម្ហូបប្រពៃណីខ្មែរ គ្រឿងផ្សំ និងសហគមន៍ PISA
                    </p>

                    {/* Featured Dish Preview Card */}
                    <div className="mt-8 flex items-center gap-4 rounded-[20px] border border-white/10 bg-ink-light/80 p-4 backdrop-blur-sm">
                        <img
                            src="https://images.unsplash.com/photo-1562967916-eb82221dfb92?w=400"
                            alt="Fish Amok"
                            className="h-16 w-16 shrink-0 rounded-[14px] object-cover ring-1 ring-white/15"
                        />
                        <div className="min-w-0 flex-1">
                            <div className="flex items-center justify-between gap-2">
                                <p className="truncate text-sm font-semibold text-white">
                                    Fish Amok (Amok Trey)
                                </p>
                                <span className="shrink-0 rounded-full bg-honey/20 px-2.5 py-0.5 text-xs font-bold text-honey">
                                    4.9 ★
                                </span>
                            </div>
                            <p className="mt-0.5 truncate text-xs text-zinc-400">
                                អាម៉ុកត្រី · Traditional Khmer Soup · 35 min
                            </p>
                            <div className="mt-2 flex flex-wrap gap-2 text-[11px] text-zinc-300">
                                <span className="rounded-full bg-white/10 px-2.5 py-0.5">
                                    Bilingual EN/KM
                                </span>
                                <span className="rounded-full bg-white/10 px-2.5 py-0.5">
                                    REST API v1
                                </span>
                                <span className="rounded-full bg-white/10 px-2.5 py-0.5">
                                    Live Sync
                                </span>
                            </div>
                        </div>
                    </div>
                </div>

                {/* Bottom Meta */}
                <div className="relative z-10 flex items-center justify-between border-t border-white/10 pt-6 text-xs text-zinc-400">
                    <span>Powered by Laravel for Go &amp; Inertia</span>
                    <span>PISA Flutter Companion</span>
                </div>
            </aside>

            {/* Right Sign-In Form Panel */}
            <main className="flex flex-col items-center justify-center px-6 py-12 sm:px-10 lg:col-span-6 xl:col-span-5">
                <div className="w-full max-w-md">
                    {/* Mobile Brand Mark */}
                    <div className="mb-8 flex flex-col items-center text-center lg:items-start lg:text-left">
                        <div className="mb-4 flex h-14 w-14 items-center justify-center rounded-[18px] bg-ink text-xl font-bold text-honey shadow-md lg:hidden">
                            P
                        </div>
                        <h2 className="text-2xl font-bold tracking-tight text-ink-950">
                            Sign in to PISA Admin
                        </h2>
                        <p className="mt-1.5 text-sm text-ink-secondary">
                            Enter your administrator credentials to access the dashboard.
                        </p>
                    </div>

                    <div className="rounded-[20px] border border-outline bg-surface p-7 shadow-xs sm:p-8">
                        <Form action="/login" method="post" className="flex flex-col gap-5">
                            {({ errors, processing }) => (
                                <>
                                    {/* Email Field */}
                                    <div className="flex flex-col gap-1.5">
                                        <label
                                            htmlFor="email"
                                            className="text-xs font-semibold tracking-wide text-ink-950 uppercase"
                                        >
                                            Email Address
                                        </label>
                                        <div className="relative">
                                            <span className="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-ink-muted">
                                                <svg
                                                    className="h-4.5 w-4.5"
                                                    viewBox="0 0 24 24"
                                                    fill="none"
                                                    stroke="currentColor"
                                                    strokeWidth="1.8"
                                                >
                                                    <rect
                                                        x="3"
                                                        y="5"
                                                        width="18"
                                                        height="14"
                                                        rx="2.5"
                                                    />
                                                    <path d="m4 7 8 6 8-6" />
                                                </svg>
                                            </span>
                                            <input
                                                id="email"
                                                name="email"
                                                type="email"
                                                autoComplete="email"
                                                required
                                                placeholder="chef@pisa.app"
                                                className="w-full rounded-[14px] border border-outline bg-surface py-3 pr-4 pl-11 text-sm text-ink-950 placeholder:text-ink-muted outline-none transition focus:border-ink focus:ring-2 focus:ring-ink/10"
                                            />
                                        </div>
                                        {errors.email && (
                                            <p className="text-xs font-medium text-semantic-error">
                                                {errors.email}
                                            </p>
                                        )}
                                    </div>

                                    {/* Password Field */}
                                    <div className="flex flex-col gap-1.5">
                                        <label
                                            htmlFor="password"
                                            className="text-xs font-semibold tracking-wide text-ink-950 uppercase"
                                        >
                                            Password
                                        </label>
                                        <div className="relative">
                                            <span className="pointer-events-none absolute inset-y-0 left-3.5 flex items-center text-ink-muted">
                                                <svg
                                                    className="h-4.5 w-4.5"
                                                    viewBox="0 0 24 24"
                                                    fill="none"
                                                    stroke="currentColor"
                                                    strokeWidth="1.8"
                                                >
                                                    <rect
                                                        x="4"
                                                        y="11"
                                                        width="16"
                                                        height="9"
                                                        rx="2.5"
                                                    />
                                                    <path d="M8 11V7a4 4 0 0 1 8 0v4" />
                                                </svg>
                                            </span>
                                            <input
                                                id="password"
                                                name="password"
                                                type={showPassword ? 'text' : 'password'}
                                                autoComplete="current-password"
                                                required
                                                placeholder="Enter your password"
                                                className="w-full rounded-[14px] border border-outline bg-surface py-3 pr-16 pl-11 text-sm text-ink-950 placeholder:text-ink-muted outline-none transition focus:border-ink focus:ring-2 focus:ring-ink/10"
                                            />
                                            <button
                                                type="button"
                                                onClick={() => setShowPassword((prev) => !prev)}
                                                className="absolute inset-y-0 right-3 flex cursor-pointer items-center text-xs font-semibold text-ink-secondary hover:text-ink-950"
                                            >
                                                {showPassword ? 'Hide' : 'Show'}
                                            </button>
                                        </div>
                                        {errors.password && (
                                            <p className="text-xs font-medium text-semantic-error">
                                                {errors.password}
                                            </p>
                                        )}
                                    </div>

                                    {/* Remember Me */}
                                    <div className="flex items-center justify-between pt-0.5">
                                        <label className="flex cursor-pointer items-center gap-2 text-sm text-ink-secondary">
                                            <input
                                                type="checkbox"
                                                name="remember"
                                                className="h-4 w-4 rounded border-outline accent-ink"
                                            />
                                            Keep me signed in
                                        </label>
                                        <span className="text-xs font-medium text-culinary">
                                            Admin Access
                                        </span>
                                    </div>

                                    {/* Submit Button */}
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="mt-1 flex w-full cursor-pointer items-center justify-center gap-2 rounded-[14px] bg-ink px-4 py-3.5 text-sm font-semibold text-white transition hover:bg-ink-light disabled:cursor-not-allowed disabled:opacity-60"
                                    >
                                        {processing ? 'Signing in...' : 'Sign In'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>

                    <p className="mt-6 text-center text-xs text-ink-muted">
                        Protected session authentication · PISA Culinary Studio
                    </p>
                </div>
            </main>
        </div>
    );
}
