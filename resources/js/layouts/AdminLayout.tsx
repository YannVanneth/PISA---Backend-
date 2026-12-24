import { Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import type { SharedPageProps } from '../types/admin';

type AdminLayoutProps = {
    title: string;
    subtitle?: string;
    actions?: ReactNode;
    children: ReactNode;
};

const navItems = [
    { href: '/admin', label: 'Overview', match: (url: string) => url === '/admin' || url === '/admin/' },
    { href: '/admin/recipes', label: 'Recipes', match: (url: string) => url.startsWith('/admin/recipes') },
    { href: '/admin/categories', label: 'Categories', match: (url: string) => url.startsWith('/admin/categories') },
    { href: '/admin/users', label: 'Users', match: (url: string) => url.startsWith('/admin/users') },
    { href: '/admin/comments', label: 'Comments', match: (url: string) => url.startsWith('/admin/comments') },
    {
        href: '/admin/notifications',
        label: 'Notifications',
        match: (url: string) => url.startsWith('/admin/notifications'),
    },
];

export default function AdminLayout({ title, subtitle, actions, children }: AdminLayoutProps) {
    const page = usePage<SharedPageProps>();
    const currentUrl = page.url.split('?')[0];
    const user = page.props.auth?.user;
    const flashToast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const [toast, setToast] = useState<string | null>(flashToast);
    const [mobileOpen, setMobileOpen] = useState(false);

    useEffect(() => {
        setToast(flashToast);
        if (!flashToast) return;
        const timer = window.setTimeout(() => setToast(null), 4000);
        return () => window.clearTimeout(timer);
    }, [flashToast]);

    const displayName = user
        ? [user.first_name, user.last_name].filter(Boolean).join(' ') || user.email
        : 'Admin';

    return (
        <div className="min-h-screen bg-canvas text-ink-950">
            <Head title={`${title} — PISA Admin`} />

            <div className="flex min-h-screen">
                {/* Desktop sidebar */}
                <aside className="hidden w-64 shrink-0 flex-col border-r border-outline bg-surface lg:flex">
                    <div className="flex h-16 items-center gap-3 border-b border-outline px-6">
                        <div className="flex h-9 w-9 items-center justify-center rounded-[12px] bg-ink text-sm font-bold text-honey shadow-xs">
                            P
                        </div>
                        <div>
                            <p className="text-sm font-bold tracking-tight text-ink-950">PISA</p>
                            <p className="text-[11px] font-medium text-ink-secondary">
                                Culinary Admin Studio
                            </p>
                        </div>
                    </div>

                    <nav className="flex flex-1 flex-col gap-1 p-4">
                        {navItems.map((item) => {
                            const active = item.match(currentUrl);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    prefetch
                                    className={`flex items-center rounded-[14px] px-3.5 py-2.5 text-sm font-medium transition ${
                                        active
                                            ? 'bg-ink text-white shadow-xs'
                                            : 'text-ink-secondary hover:bg-surface-variant hover:text-ink-950'
                                    }`}
                                >
                                    {active && (
                                        <span className="mr-2.5 h-1.5 w-1.5 rounded-full bg-honey" />
                                    )}
                                    {item.label}
                                </Link>
                            );
                        })}
                    </nav>

                    <div className="border-t border-outline p-4">
                        <div className="mb-3 flex items-center gap-3 px-2">
                            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-amber-soft text-xs font-bold text-culinary ring-1 ring-culinary/20">
                                {displayName.slice(0, 1).toUpperCase()}
                            </div>
                            <div className="min-w-0">
                                <p className="truncate text-sm font-semibold text-ink-950">
                                    {displayName}
                                </p>
                                <p className="truncate text-xs text-ink-secondary">{user?.email}</p>
                            </div>
                        </div>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="w-full cursor-pointer rounded-[12px] border border-outline bg-surface px-3 py-2 text-left text-xs font-medium text-ink-secondary transition hover:bg-surface-variant hover:text-ink-950"
                        >
                            Sign out
                        </Link>
                    </div>
                </aside>

                {/* Mobile navigation drawer */}
                {mobileOpen && (
                    <div className="fixed inset-0 z-40 flex lg:hidden">
                        <div
                            className="fixed inset-0 bg-ink-950/40"
                            onClick={() => setMobileOpen(false)}
                        />
                        <div className="relative z-50 flex w-64 flex-col bg-surface shadow-xl">
                            <div className="flex h-16 items-center justify-between border-b border-outline px-5">
                                <span className="text-sm font-bold text-ink-950">PISA Admin</span>
                                <button
                                    type="button"
                                    onClick={() => setMobileOpen(false)}
                                    className="rounded-lg px-2 py-1 text-sm text-ink-secondary hover:bg-surface-variant"
                                >
                                    Close
                                </button>
                            </div>
                            <nav className="flex flex-1 flex-col gap-1 p-4">
                                {navItems.map((item) => {
                                    const active = item.match(currentUrl);
                                    return (
                                        <Link
                                            key={item.href}
                                            href={item.href}
                                            onClick={() => setMobileOpen(false)}
                                            className={`rounded-[14px] px-3.5 py-2.5 text-sm font-medium ${
                                                active
                                                    ? 'bg-ink text-white'
                                                    : 'text-ink-secondary hover:bg-surface-variant'
                                            }`}
                                        >
                                            {item.label}
                                        </Link>
                                    );
                                })}
                            </nav>
                            <div className="border-t border-outline p-4">
                                <Link
                                    href="/logout"
                                    method="post"
                                    as="button"
                                    className="w-full rounded-[12px] border border-outline px-3 py-2 text-left text-xs font-medium text-ink-secondary"
                                >
                                    Sign out
                                </Link>
                            </div>
                        </div>
                    </div>
                )}

                {/* Main workspace */}
                <div className="flex min-w-0 flex-1 flex-col">
                    <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-outline bg-canvas/90 px-4 backdrop-blur-sm sm:px-8">
                        <div className="flex items-center gap-3">
                            <button
                                type="button"
                                onClick={() => setMobileOpen(true)}
                                className="rounded-[12px] border border-outline bg-surface px-2.5 py-1.5 text-xs font-medium text-ink-950 lg:hidden"
                            >
                                Menu
                            </button>
                            <div>
                                <h1 className="text-lg font-bold tracking-tight text-ink-950">
                                    {title}
                                </h1>
                                {subtitle && (
                                    <p className="text-xs text-ink-secondary">{subtitle}</p>
                                )}
                            </div>
                        </div>

                        <div className="flex items-center gap-3">
                            {actions}
                            {!actions && (
                                <Link
                                    href="/admin/recipes/create"
                                    className="rounded-[14px] bg-ink px-4 py-2 text-sm font-semibold text-white transition hover:bg-ink-light"
                                >
                                    + New Recipe
                                </Link>
                            )}
                        </div>
                    </header>

                    <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-6 sm:px-8">
                        {toast && (
                            <div className="mb-6 flex items-center justify-between rounded-[16px] border border-semantic-success/30 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                                <span>{toast}</span>
                                <button
                                    type="button"
                                    onClick={() => setToast(null)}
                                    className="text-xs font-semibold text-emerald-700 hover:text-emerald-900"
                                >
                                    Dismiss
                                </button>
                            </div>
                        )}
                        {children}
                    </main>
                </div>
            </div>
        </div>
    );
}
