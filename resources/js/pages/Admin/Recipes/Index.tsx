import { Link, router } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { Category, PaginationMeta, Recipe } from '../../../types/admin';

type RecipesIndexProps = {
    recipes: Recipe[];
    categories: Category[];
    filters: {
        q?: string;
        category_id?: number;
    };
    meta: PaginationMeta;
};

export default function RecipesIndex({
    recipes,
    categories,
    filters,
    meta,
}: RecipesIndexProps) {
    const [q, setQ] = useState(filters.q ?? '');
    const [categoryId, setCategoryId] = useState(
        filters.category_id ? String(filters.category_id) : '',
    );

    function applyFilters(event: FormEvent) {
        event.preventDefault();
        router.get(
            '/admin/recipes',
            {
                q: q.trim() || undefined,
                category_id: categoryId || undefined,
            },
            { preserveState: true, replace: true },
        );
    }

    function resetFilters() {
        setQ('');
        setCategoryId('');
        router.get('/admin/recipes', {}, { preserveState: true, replace: true });
    }

    function deleteRecipe(recipe: Recipe) {
        if (!window.confirm(`Delete "${recipe.title_en}"? This cannot be undone.`)) {
            return;
        }
        router.delete(`/admin/recipes/${recipe.id}`, { preserveScroll: true });
    }

    function goToPage(page: number) {
        router.get(
            '/admin/recipes',
            {
                q: q.trim() || undefined,
                category_id: categoryId || undefined,
                page,
            },
            { preserveState: true },
        );
    }

    return (
        <AdminLayout
            title="Recipes"
            subtitle={`${meta.total} recipes in catalog`}
            actions={
                <Link
                    href="/admin/recipes/create"
                    className="rounded-[14px] bg-ink px-4 py-2 text-sm font-semibold text-white transition hover:bg-ink-light"
                >
                    + New Recipe
                </Link>
            }
        >
            {/* Search & Category Filter */}
            <form
                onSubmit={applyFilters}
                className="mb-6 flex flex-wrap items-center gap-3 rounded-[20px] border border-outline bg-surface p-4"
            >
                <input
                    type="search"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    placeholder="Search English or Khmer title..."
                    className="min-w-60 flex-1 rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 placeholder:text-ink-muted outline-none focus:border-ink"
                />
                <select
                    value={categoryId}
                    onChange={(e) => setCategoryId(e.target.value)}
                    className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                >
                    <option value="">All categories</option>
                    {categories.map((cat) => (
                        <option key={cat.id} value={cat.id}>
                            {cat.name_en}
                            {cat.name_km ? ` (${cat.name_km})` : ''}
                        </option>
                    ))}
                </select>
                <button
                    type="submit"
                    className="cursor-pointer rounded-[14px] bg-ink px-5 py-2.5 text-sm font-semibold text-white hover:bg-ink-light"
                >
                    Filter
                </button>
                {Boolean(filters.q || filters.category_id) && (
                    <button
                        type="button"
                        onClick={resetFilters}
                        className="cursor-pointer rounded-[14px] border border-outline px-3.5 py-2.5 text-sm font-medium text-ink-secondary hover:bg-surface-variant"
                    >
                        Reset
                    </button>
                )}
            </form>

            {/* Recipes Table */}
            <div className="overflow-hidden rounded-[20px] border border-outline bg-surface">
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-outline bg-canvas text-xs font-semibold text-ink-secondary uppercase">
                            <tr>
                                <th className="px-5 py-3.5">Recipe</th>
                                <th className="px-5 py-3.5">Category</th>
                                <th className="px-5 py-3.5">Duration</th>
                                <th className="px-5 py-3.5">Details</th>
                                <th className="px-5 py-3.5">Rating</th>
                                <th className="px-5 py-3.5 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-surface-variant">
                            {recipes.length === 0 ? (
                                <tr>
                                    <td
                                        colSpan={6}
                                        className="px-5 py-12 text-center text-ink-secondary"
                                    >
                                        No recipes match your filters.
                                    </td>
                                </tr>
                            ) : (
                                recipes.map((recipe) => (
                                    <tr key={recipe.id} className="hover:bg-canvas/70">
                                        <td className="px-5 py-3.5">
                                            <div className="flex items-center gap-3">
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
                                                    <p className="font-semibold text-ink-950">
                                                        {recipe.title_en}
                                                    </p>
                                                    <p className="text-xs text-ink-secondary">
                                                        {recipe.title_km || 'No Khmer title'}
                                                    </p>
                                                </div>
                                            </div>
                                        </td>
                                        <td className="px-5 py-3.5">
                                            <span className="inline-flex rounded-full bg-amber-soft px-2.5 py-0.5 text-xs font-semibold text-culinary">
                                                {recipe.category?.name_en ?? 'Uncategorized'}
                                            </span>
                                        </td>
                                        <td className="px-5 py-3.5 text-ink-secondary">
                                            {recipe.duration} min
                                        </td>
                                        <td className="px-5 py-3.5 text-xs text-ink-secondary">
                                            {recipe.ingredients.length} ingredients ·{' '}
                                            {recipe.cooking_steps.length} steps
                                        </td>
                                        <td className="px-5 py-3.5 font-medium text-ink-950 tabular-nums">
                                            {recipe.rating_count > 0 ? (
                                                <span>
                                                    {recipe.average_rating.toFixed(1)}{' '}
                                                    <span className="text-honey">★</span>{' '}
                                                    <span className="text-xs text-ink-muted">
                                                        ({recipe.rating_count})
                                                    </span>
                                                </span>
                                            ) : (
                                                '—'
                                            )}
                                        </td>
                                        <td className="px-5 py-3.5 text-right">
                                            <div className="inline-flex items-center gap-2">
                                                <Link
                                                    href={`/admin/recipes/${recipe.id}/edit`}
                                                    className="rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                                                >
                                                    Edit
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => deleteRecipe(recipe)}
                                                    className="cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-3 py-1.5 text-xs font-semibold text-semantic-error hover:bg-red-50"
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>

                {/* Pagination */}
                {meta.last_page > 1 && (
                    <div className="flex items-center justify-between border-t border-outline px-5 py-3.5 text-xs text-ink-secondary">
                        <span>
                            Page {meta.current_page} of {meta.last_page} ({meta.total} total)
                        </span>
                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                disabled={meta.current_page <= 1}
                                onClick={() => goToPage(meta.current_page - 1)}
                                className="cursor-pointer rounded-[12px] border border-outline px-3 py-1.5 font-semibold text-ink-950 hover:bg-surface-variant disabled:cursor-not-allowed disabled:opacity-40"
                            >
                                Previous
                            </button>
                            <button
                                type="button"
                                disabled={meta.current_page >= meta.last_page}
                                onClick={() => goToPage(meta.current_page + 1)}
                                className="cursor-pointer rounded-[12px] border border-outline px-3 py-1.5 font-semibold text-ink-950 hover:bg-surface-variant disabled:cursor-not-allowed disabled:opacity-40"
                            >
                                Next
                            </button>
                        </div>
                    </div>
                )}
            </div>
        </AdminLayout>
    );
}
