import { Link, usePage } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';
import type { CommentItem, Recipe, SharedPageProps } from '../../types/admin';

type DashboardProps = {
    stats: {
        recipes: number;
        recipes_with_khmer: number;
        total_views: number;
        categories: number;
        active_categories: number;
        users: number;
        verified_users: number;
        comments: number;
        comment_likes: number;
        favorites: number;
        ratings: number;
        average_rating: number;
        notifications: number;
        unread_notifications: number;
    };
    topRecipes: Recipe[];
    recentComments: CommentItem[];
    categoryStats: {
        id: number;
        name_en: string;
        name_km: string;
        recipe_count: number;
    }[];
    ratingDistribution: {
        stars: number;
        count: number;
    }[];
};

function formatCompact(n: number): string {
    return new Intl.NumberFormat('en-US').format(n);
}

export default function Dashboard({
    stats,
    topRecipes,
    recentComments,
    categoryStats,
    ratingDistribution,
}: DashboardProps) {
    const user = usePage<SharedPageProps>().props.auth?.user;
    const greetingName = user?.first_name || 'Chef';

    const verifiedPct =
        stats.users > 0 ? Math.round((stats.verified_users / stats.users) * 100) : 0;
    const khmerPct =
        stats.recipes > 0 ? Math.round((stats.recipes_with_khmer / stats.recipes) * 100) : 0;
    const avgViewsPerRecipe =
        stats.recipes > 0 ? Math.round(stats.total_views / stats.recipes) : 0;

    const maxCategoryCount = Math.max(1, ...categoryStats.map((c) => c.recipe_count));
    const totalRatings = Math.max(1, stats.ratings);

    return (
        <AdminLayout
            title="Overview"
            subtitle="Real-time KPIs, recipe performance, and community health."
        >
            {/* Hero Banner — Midnight Ink + Warm Honey Gold */}
            <section className="relative overflow-hidden rounded-[20px] border border-ink-light bg-linear-to-br from-ink via-ink to-ink-light p-6 text-white sm:p-7">
                <div className="relative z-10 flex flex-col justify-between gap-6 lg:flex-row lg:items-center">
                    <div>
                        <span className="inline-flex items-center gap-1.5 rounded-full bg-honey/15 px-3 py-1 text-xs font-semibold text-honey ring-1 ring-honey/30">
                            <span className="h-1.5 w-1.5 rounded-full bg-honey" />
                            PISA Culinary Studio · Live
                        </span>
                        <h2 className="mt-3 text-2xl font-bold tracking-tight text-white">
                            Welcome back, {greetingName}
                        </h2>
                        <p className="mt-1 text-sm text-zinc-300">
                            Your catalog has{' '}
                            <span className="font-semibold text-white">
                                {formatCompact(stats.recipes)} recipes
                            </span>{' '}
                            generating{' '}
                            <span className="font-semibold text-white">
                                {formatCompact(stats.total_views)} views
                            </span>{' '}
                            with an average rating of{' '}
                            <span className="font-semibold text-honey">
                                {stats.ratings > 0 ? `${stats.average_rating.toFixed(1)} ★` : '—'}
                            </span>
                            .
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2.5">
                        <Link
                            href="/admin/recipes/create"
                            className="rounded-[14px] bg-honey px-4 py-2.5 text-sm font-bold text-ink-950 transition hover:bg-amber-400"
                        >
                            + Add New Recipe
                        </Link>
                        <Link
                            href="/admin/notifications"
                            className="rounded-[14px] bg-white/10 px-4 py-2.5 text-sm font-medium text-white ring-1 ring-white/15 transition hover:bg-white/15"
                        >
                            Send Broadcast
                        </Link>
                    </div>
                </div>
            </section>

            {/* Primary KPI Cards Grid (6 cards matching PISA Flutter AppColors) */}
            <section className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {/* KPI 1: Total Recipes */}
                <Link
                    href="/admin/recipes"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-culinary/50"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Total Recipes
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {formatCompact(stats.recipes)}
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-amber-soft text-culinary">
                            <svg
                                className="h-5 w-5"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="1.9"
                            >
                                <path
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    d="M4 6h16M4 12h16M4 18h10"
                                />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="font-semibold text-semantic-success">
                            {khmerPct}% bilingual (EN + KM)
                        </span>
                        <span className="text-ink-muted group-hover:text-ink-950">Manage →</span>
                    </div>
                </Link>

                {/* KPI 2: Total Views */}
                <Link
                    href="/admin/recipes"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-ink/40"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Total Recipe Views
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {formatCompact(stats.total_views)}
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-surface-variant text-ink">
                            <svg
                                className="h-5 w-5"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="1.9"
                            >
                                <path
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    d="M2.25 12s3.75-7.5 9.75-7.5S21.75 12 21.75 12s-3.75 7.5-9.75 7.5S2.25 12 2.25 12Z"
                                />
                                <circle cx="12" cy="12" r="3" />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="text-ink-secondary">
                            Avg{' '}
                            <strong className="text-ink-950">
                                {formatCompact(avgViewsPerRecipe)}
                            </strong>{' '}
                            views / dish
                        </span>
                        <span className="text-ink-muted group-hover:text-ink-950">Catalog →</span>
                    </div>
                </Link>

                {/* KPI 3: Average Rating */}
                <Link
                    href="/admin/recipes"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-honey/60"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Average Rating
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {stats.ratings > 0 ? stats.average_rating.toFixed(1) : '—'}
                                <span className="ml-1.5 text-lg font-semibold text-honey">★</span>
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-amber-soft text-honey">
                            <svg className="h-5 w-5" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M12 2l2.92 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l7.08-1.01L12 2z" />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="text-ink-secondary">
                            Across{' '}
                            <strong className="text-ink-950">{formatCompact(stats.ratings)}</strong>{' '}
                            ratings
                        </span>
                        <span className="rounded-full bg-amber-soft px-2.5 py-0.5 font-semibold text-culinary">
                            Out of 5.0
                        </span>
                    </div>
                </Link>

                {/* KPI 4: Registered Users */}
                <Link
                    href="/admin/users"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-semantic-success/50"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Registered Users
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {formatCompact(stats.users)}
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-emerald-50 text-semantic-success">
                            <svg
                                className="h-5 w-5"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="1.9"
                            >
                                <path
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    d="M16 19c0-2.2-2.2-4-5-4s-5 1.8-5 4M11 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7Zm8 8c0-1.6-1.1-3-2.8-3.6M16.5 4.3a3.5 3.5 0 0 1 0 6.4"
                                />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="font-semibold text-semantic-success">
                            {stats.verified_users} verified ({verifiedPct}%)
                        </span>
                        <span className="text-ink-muted group-hover:text-ink-950">Directory →</span>
                    </div>
                </Link>

                {/* KPI 5: Comments & Likes */}
                <Link
                    href="/admin/comments"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-ink/40"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Comments & Likes
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {formatCompact(stats.comments)}
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-surface-variant text-ink">
                            <svg
                                className="h-5 w-5"
                                viewBox="0 0 24 24"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth="1.9"
                            >
                                <path
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    d="M7 8h10M7 12h6m-7 8 3.5-3H18a3 3 0 0 0 3-3V7a3 3 0 0 0-3-3H6a3 3 0 0 0-3 3v7a3 3 0 0 0 3 3v3Z"
                                />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="text-ink-secondary">
                            <strong className="text-ink-950">
                                {formatCompact(stats.comment_likes)}
                            </strong>{' '}
                            total reactions
                        </span>
                        <span className="text-ink-muted group-hover:text-ink-950">Moderate →</span>
                    </div>
                </Link>

                {/* KPI 6: Saved Favorites */}
                <Link
                    href="/admin/categories"
                    className="group rounded-[20px] border border-outline bg-surface p-5 transition hover:-translate-y-0.5 hover:border-coral/40"
                >
                    <div className="flex items-start justify-between">
                        <div>
                            <p className="text-xs font-semibold tracking-wide text-ink-secondary uppercase">
                                Saved Favorites
                            </p>
                            <p className="mt-2 text-3xl font-bold tracking-tight text-ink-950 tabular-nums">
                                {formatCompact(stats.favorites)}
                            </p>
                        </div>
                        <div className="flex h-11 w-11 items-center justify-center rounded-[14px] bg-rose-50 text-coral">
                            <svg className="h-5 w-5" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z" />
                            </svg>
                        </div>
                    </div>
                    <div className="mt-4 flex items-center justify-between border-t border-surface-variant pt-3 text-xs">
                        <span className="text-ink-secondary">
                            <strong className="text-ink-950">
                                {stats.active_categories}/{stats.categories}
                            </strong>{' '}
                            active categories
                        </span>
                        <span className="text-ink-muted group-hover:text-ink-950">
                            Categories →
                        </span>
                    </div>
                </Link>
            </section>

            {/* Analytics Row: Category Distribution + Rating Breakdown */}
            <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-5">
                <section className="rounded-[20px] border border-outline bg-surface p-6 lg:col-span-3">
                    <div className="mb-5 flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-bold text-ink-950">
                                Category Distribution
                            </h2>
                            <p className="text-xs text-ink-secondary">
                                Recipe coverage across Khmer culinary categories
                            </p>
                        </div>
                        <Link
                            href="/admin/categories"
                            className="rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                        >
                            Manage
                        </Link>
                    </div>
                    <div className="flex flex-col gap-4">
                        {categoryStats.length === 0 ? (
                            <p className="text-sm text-ink-secondary">No categories created yet.</p>
                        ) : (
                            categoryStats.map((cat) => {
                                const share =
                                    stats.recipes > 0
                                        ? Math.round((cat.recipe_count / stats.recipes) * 100)
                                        : 0;
                                const widthPct =
                                    cat.recipe_count > 0
                                        ? Math.max(
                                              10,
                                              Math.round((cat.recipe_count / maxCategoryCount) * 100),
                                          )
                                        : 0;
                                return (
                                    <div key={cat.id} className="flex flex-col gap-1.5">
                                        <div className="flex items-center justify-between text-xs">
                                            <span className="font-semibold text-ink-950">
                                                {cat.name_en}
                                                {cat.name_km && (
                                                    <span className="ml-1.5 font-normal text-ink-muted">
                                                        {cat.name_km}
                                                    </span>
                                                )}
                                            </span>
                                            <span className="tabular-nums text-ink-secondary">
                                                <strong className="text-ink-950">
                                                    {cat.recipe_count}
                                                </strong>{' '}
                                                ({share}%)
                                            </span>
                                        </div>
                                        <div className="h-2.5 w-full overflow-hidden rounded-full bg-surface-variant">
                                            <div
                                                className="h-full rounded-full bg-linear-to-r from-culinary to-honey transition-all"
                                                style={{ width: `${widthPct}%` }}
                                            />
                                        </div>
                                    </div>
                                );
                            })
                        )}
                    </div>
                </section>

                <section className="rounded-[20px] border border-outline bg-surface p-6 lg:col-span-2">
                    <div className="mb-5 flex items-center justify-between">
                        <div>
                            <h2 className="text-sm font-bold text-ink-950">Rating Breakdown</h2>
                            <p className="text-xs text-ink-secondary">
                                {formatCompact(stats.ratings)} total user reviews
                            </p>
                        </div>
                        <span className="rounded-full bg-amber-soft px-3 py-1 text-sm font-bold text-culinary tabular-nums">
                            {stats.ratings > 0 ? `${stats.average_rating.toFixed(1)} ★` : '—'}
                        </span>
                    </div>
                    <div className="flex flex-col gap-3">
                        {ratingDistribution.map((bucket) => {
                            const pct = Math.round((bucket.count / totalRatings) * 100);
                            return (
                                <div key={bucket.stars} className="flex items-center gap-3 text-xs">
                                    <span className="w-8 shrink-0 font-semibold text-ink-950 tabular-nums">
                                        {bucket.stars} ★
                                    </span>
                                    <div className="h-2.5 flex-1 overflow-hidden rounded-full bg-surface-variant">
                                        <div
                                            className="h-full rounded-full bg-honey"
                                            style={{
                                                width: `${bucket.count > 0 ? Math.max(8, pct) : 0}%`,
                                            }}
                                        />
                                    </div>
                                    <span className="w-10 shrink-0 text-right text-ink-secondary tabular-nums">
                                        {bucket.count}
                                    </span>
                                </div>
                            );
                        })}
                    </div>
                </section>
            </div>

            {/* Bottom Row: Top Performing Recipes + Recent Comments */}
            <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
                <section className="overflow-hidden rounded-[20px] border border-outline bg-surface lg:col-span-2">
                    <div className="flex items-center justify-between border-b border-outline px-6 py-4">
                        <div>
                            <h2 className="text-sm font-bold text-ink-950">
                                Top Performing Recipes
                            </h2>
                            <p className="text-xs text-ink-secondary">
                                Ranked by views and community rating
                            </p>
                        </div>
                        <Link
                            href="/admin/recipes"
                            className="text-xs font-semibold text-culinary hover:text-ink-950"
                        >
                            View all →
                        </Link>
                    </div>
                    {topRecipes.length === 0 ? (
                        <div className="p-8 text-center text-sm text-ink-secondary">
                            No recipes yet. Create your first dish to get started.
                        </div>
                    ) : (
                        <div className="divide-y divide-surface-variant">
                            {topRecipes.map((recipe, idx) => (
                                <div
                                    key={recipe.id}
                                    className="flex items-center justify-between gap-4 px-6 py-3.5 transition hover:bg-canvas"
                                >
                                    <div className="flex min-w-0 items-center gap-3.5">
                                        <span className="w-5 shrink-0 text-xs font-bold text-ink-muted tabular-nums">
                                            #{idx + 1}
                                        </span>
                                        {recipe.image_urls[0] ? (
                                            <img
                                                src={recipe.image_urls[0]}
                                                alt={recipe.title_en}
                                                className="h-11 w-11 shrink-0 rounded-[12px] object-cover ring-1 ring-outline"
                                            />
                                        ) : (
                                            <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-[12px] bg-surface-variant text-xs text-ink-muted">
                                                —
                                            </div>
                                        )}
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-semibold text-ink-950">
                                                {recipe.title_en}
                                            </p>
                                            <p className="truncate text-xs text-ink-secondary">
                                                {recipe.title_km || '—'} ·{' '}
                                                {recipe.category?.name_en ?? 'Uncategorized'} ·{' '}
                                                {recipe.duration} min
                                            </p>
                                        </div>
                                    </div>
                                    <div className="flex shrink-0 items-center gap-4">
                                        <div className="text-right text-xs tabular-nums">
                                            <p className="font-semibold text-ink-950">
                                                {formatCompact(recipe.view_count)} views
                                            </p>
                                            <p className="font-medium text-culinary">
                                                {recipe.rating_count > 0
                                                    ? `${recipe.average_rating.toFixed(1)} ★ (${recipe.rating_count})`
                                                    : 'Unrated'}
                                            </p>
                                        </div>
                                        <Link
                                            href={`/admin/recipes/${recipe.id}/edit`}
                                            className="rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                                        >
                                            Edit
                                        </Link>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </section>

                <section className="overflow-hidden rounded-[20px] border border-outline bg-surface">
                    <div className="flex items-center justify-between border-b border-outline px-6 py-4">
                        <div>
                            <h2 className="text-sm font-bold text-ink-950">Recent Comments</h2>
                            <p className="text-xs text-ink-secondary">Latest community feedback</p>
                        </div>
                        <Link
                            href="/admin/comments"
                            className="text-xs font-semibold text-culinary hover:text-ink-950"
                        >
                            Moderate →
                        </Link>
                    </div>
                    {recentComments.length === 0 ? (
                        <div className="p-8 text-center text-sm text-ink-secondary">
                            No comments posted yet.
                        </div>
                    ) : (
                        <div className="divide-y divide-surface-variant">
                            {recentComments.map((comment) => (
                                <div key={comment.id} className="px-6 py-4">
                                    <div className="flex items-center justify-between gap-2 text-xs">
                                        <span className="font-semibold text-ink-950">
                                            {comment.author
                                                ? `${comment.author.first_name} ${comment.author.last_name}`.trim() ||
                                                  comment.author.email
                                                : 'Unknown User'}
                                        </span>
                                        <span className="text-ink-muted">
                                            {comment.react_count} likes
                                        </span>
                                    </div>
                                    {comment.recipe_title && (
                                        <p className="mt-0.5 text-xs font-semibold text-culinary">
                                            on {comment.recipe_title}
                                        </p>
                                    )}
                                    <p className="mt-1.5 line-clamp-2 text-sm text-ink-secondary">
                                        {comment.content}
                                    </p>
                                </div>
                            ))}
                        </div>
                    )}
                </section>
            </div>
        </AdminLayout>
    );
}
