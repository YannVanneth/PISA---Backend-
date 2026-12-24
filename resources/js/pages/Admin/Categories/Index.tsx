import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { Category } from '../../../types/admin';

type CategoriesIndexProps = {
    categories: Category[];
};

export default function CategoriesIndex({ categories }: CategoriesIndexProps) {
    const [editingId, setEditingId] = useState<number | null>(null);

    function deleteCategory(cat: Category) {
        if (
            !window.confirm(
                `Delete "${cat.name_en}"? Recipes in this category will also be removed.`,
            )
        ) {
            return;
        }
        router.delete(`/admin/categories/${cat.id}`, { preserveScroll: true });
    }

    return (
        <AdminLayout
            title="Categories"
            subtitle="Organize Khmer dishes into bilingual recipe categories."
        >
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                {/* Create Category Form */}
                <section className="h-fit rounded-[20px] border border-outline bg-surface p-6">
                    <h2 className="mb-4 text-sm font-bold text-ink-950">New Category</h2>
                    <Form
                        action="/admin/categories"
                        method="post"
                        resetOnSuccess
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Name (English) *
                                    </label>
                                    <input
                                        type="text"
                                        name="name_en"
                                        required
                                        placeholder="e.g. Noodle Soups"
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    />
                                    {errors.name_en && (
                                        <p className="text-xs text-semantic-error">
                                            {errors.name_en}
                                        </p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Name (Khmer)
                                    </label>
                                    <input
                                        type="text"
                                        name="name_km"
                                        placeholder="e.g. គុយទាវ"
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    />
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Image URL (optional)
                                    </label>
                                    <input
                                        type="url"
                                        name="image_url"
                                        placeholder="https://..."
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    />
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-[14px] bg-ink px-4 py-2.5 text-sm font-semibold text-white hover:bg-ink-light disabled:opacity-60"
                                >
                                    {processing ? 'Adding...' : 'Add Category'}
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                {/* Category List */}
                <section className="overflow-hidden rounded-[20px] border border-outline bg-surface lg:col-span-2">
                    <div className="border-b border-outline px-6 py-4">
                        <h2 className="text-sm font-bold text-ink-950">
                            All Categories ({categories.length})
                        </h2>
                    </div>
                    {categories.length === 0 ? (
                        <div className="p-8 text-center text-sm text-ink-secondary">
                            No categories yet.
                        </div>
                    ) : (
                        <div className="divide-y divide-surface-variant">
                            {categories.map((cat) => (
                                <div key={cat.id} className="px-6 py-4">
                                    {editingId === cat.id ? (
                                        <Form
                                            action={`/admin/categories/${cat.id}`}
                                            method="put"
                                            onSuccess={() => setEditingId(null)}
                                            className="flex flex-col gap-3"
                                        >
                                            {({ processing }) => (
                                                <>
                                                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                                        <input
                                                            type="text"
                                                            name="name_en"
                                                            defaultValue={cat.name_en}
                                                            required
                                                            className="rounded-[12px] border border-outline px-3 py-2 text-sm"
                                                        />
                                                        <input
                                                            type="text"
                                                            name="name_km"
                                                            defaultValue={cat.name_km}
                                                            className="rounded-[12px] border border-outline px-3 py-2 text-sm"
                                                        />
                                                    </div>
                                                    <input
                                                        type="url"
                                                        name="image_url"
                                                        defaultValue={cat.image_url ?? ''}
                                                        placeholder="Image URL"
                                                        className="rounded-[12px] border border-outline px-3 py-2 text-sm"
                                                    />
                                                    <div className="flex items-center gap-2">
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="cursor-pointer rounded-[12px] bg-ink px-3.5 py-1.5 text-xs font-semibold text-white"
                                                        >
                                                            Save
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onClick={() => setEditingId(null)}
                                                            className="cursor-pointer rounded-[12px] border border-outline px-3.5 py-1.5 text-xs font-medium text-ink-secondary"
                                                        >
                                                            Cancel
                                                        </button>
                                                    </div>
                                                </>
                                            )}
                                        </Form>
                                    ) : (
                                        <div className="flex items-center justify-between gap-4">
                                            <div>
                                                <p className="text-sm font-semibold text-ink-950">
                                                    {cat.name_en}
                                                    {cat.name_km && (
                                                        <span className="ml-2 font-normal text-ink-secondary">
                                                            ({cat.name_km})
                                                        </span>
                                                    )}
                                                </p>
                                                <p className="text-xs text-ink-secondary">
                                                    {cat.recipe_count ?? 0} recipes
                                                </p>
                                            </div>
                                            <div className="flex items-center gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => setEditingId(cat.id)}
                                                    className="cursor-pointer rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => deleteCategory(cat)}
                                                    className="cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-3 py-1.5 text-xs font-semibold text-semantic-error hover:bg-red-50"
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </div>
                                    )}
                                </div>
                            ))}
                        </div>
                    )}
                </section>
            </div>
        </AdminLayout>
    );
}
