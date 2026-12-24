import { Link, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { Category, CookingStep, Ingredient, Recipe } from '../../../types/admin';

type RecipeFormProps = {
    categories: Category[];
    recipe: Recipe | null;
};

const emptyIngredient = (): Ingredient => ({
    name_en: '',
    name_km: '',
    quantity: '',
    unit_en: '',
    unit_km: '',
    image_url: '',
});

const emptyStep = (stepNumber: number): CookingStep => ({
    step_number: stepNumber,
    instruction_en: '',
    instruction_km: '',
});

export default function RecipeForm({ categories, recipe }: RecipeFormProps) {
    const isEdit = recipe !== null;

    const [ingredients, setIngredients] = useState<Ingredient[]>(
        recipe && recipe.ingredients.length > 0 ? recipe.ingredients : [emptyIngredient()],
    );
    const [steps, setSteps] = useState<CookingStep[]>(
        recipe && recipe.cooking_steps.length > 0 ? recipe.cooking_steps : [emptyStep(1)],
    );

    const { data, setData, processing, errors } = useForm({
        category_id: recipe?.category?.id ? String(recipe.category.id) : String(categories[0]?.id ?? ''),
        title_en: recipe?.title_en ?? '',
        title_km: recipe?.title_km ?? '',
        description_en: recipe?.description_en ?? '',
        description_km: recipe?.description_km ?? '',
        image_urls_text: recipe?.image_urls.join('\n') ?? '',
        image_file: null as File | null,
        video_url: recipe?.video_url ?? '',
        duration: recipe?.duration ?? '20',
    });

    function updateIngredient(index: number, field: keyof Ingredient, value: string) {
        setIngredients((prev) =>
            prev.map((item, idx) => (idx === index ? { ...item, [field]: value } : item)),
        );
    }

    function removeIngredient(index: number) {
        setIngredients((prev) => (prev.length > 1 ? prev.filter((_, idx) => idx !== index) : prev));
    }

    function updateStep(index: number, field: keyof CookingStep, value: string) {
        setSteps((prev) =>
            prev.map((item, idx) => (idx === index ? { ...item, [field]: value } : item)),
        );
    }

    function removeStep(index: number) {
        setSteps((prev) =>
            prev.length > 1
                ? prev
                      .filter((_, idx) => idx !== index)
                      .map((item, idx) => ({ ...item, step_number: idx + 1 }))
                : prev,
        );
    }

    function submit(event: FormEvent) {
        event.preventDefault();

        const payload = {
            ...data,
            category_id: Number(data.category_id),
            ingredients_json: JSON.stringify(ingredients),
            steps_json: JSON.stringify(
                steps.map((s, idx) => ({ ...s, step_number: idx + 1 })),
            ),
        };

        if (isEdit && recipe) {
            if (data.image_file) {
                router.post(
                    `/admin/recipes/${recipe.id}`,
                    { _method: 'put', ...payload },
                    { forceFormData: true },
                );
            } else {
                router.put(`/admin/recipes/${recipe.id}`, payload);
            }
        } else {
            router.post('/admin/recipes', payload, {
                forceFormData: data.image_file !== null,
            });
        }
    }

    return (
        <AdminLayout
            title={isEdit ? `Edit: ${recipe.title_en}` : 'Create Recipe'}
            subtitle="Configure bilingual recipe details, ingredients, and step-by-step instructions."
            actions={
                <Link
                    href="/admin/recipes"
                    className="rounded-[14px] border border-outline bg-surface px-4 py-2 text-sm font-semibold text-ink-950 hover:bg-surface-variant"
                >
                    ← Back to Recipes
                </Link>
            }
        >
            <form onSubmit={submit} className="flex flex-col gap-6">
                {/* Basic Info */}
                <section className="rounded-[20px] border border-outline bg-surface p-6">
                    <h2 className="mb-4 text-sm font-bold text-ink-950">Basic Information</h2>
                    <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Title (English) *
                            </label>
                            <input
                                type="text"
                                value={data.title_en}
                                onChange={(e) => setData('title_en', e.target.value)}
                                required
                                placeholder="e.g. Fish Amok"
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            />
                            {errors.title_en && (
                                <p className="text-xs text-semantic-error">{errors.title_en}</p>
                            )}
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Title (Khmer)
                            </label>
                            <input
                                type="text"
                                value={data.title_km}
                                onChange={(e) => setData('title_km', e.target.value)}
                                placeholder="e.g. អាម៉ុកត្រី"
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            />
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Category *
                            </label>
                            <select
                                value={data.category_id}
                                onChange={(e) => setData('category_id', e.target.value)}
                                required
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            >
                                <option value="" disabled>
                                    Select a category
                                </option>
                                {categories.map((cat) => (
                                    <option key={cat.id} value={cat.id}>
                                        {cat.name_en}
                                        {cat.name_km ? ` (${cat.name_km})` : ''}
                                    </option>
                                ))}
                            </select>
                            {errors.category_id && (
                                <p className="text-xs text-semantic-error">{errors.category_id}</p>
                            )}
                        </div>

                        <div className="grid grid-cols-2 gap-3">
                            <div className="flex flex-col gap-1.5">
                                <label className="text-xs font-semibold text-ink-950">
                                    Duration (minutes)
                                </label>
                                <input
                                    type="text"
                                    value={data.duration}
                                    onChange={(e) => setData('duration', e.target.value)}
                                    placeholder="30"
                                    className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                                />
                            </div>
                            <div className="flex flex-col gap-1.5">
                                <label className="text-xs font-semibold text-ink-950">
                                    Video URL
                                </label>
                                <input
                                    type="url"
                                    value={data.video_url}
                                    onChange={(e) => setData('video_url', e.target.value)}
                                    placeholder="https://youtube.com/..."
                                    className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                                />
                            </div>
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Description (English)
                            </label>
                            <textarea
                                rows={3}
                                value={data.description_en}
                                onChange={(e) => setData('description_en', e.target.value)}
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            />
                        </div>

                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Description (Khmer)
                            </label>
                            <textarea
                                rows={3}
                                value={data.description_km}
                                onChange={(e) => setData('description_km', e.target.value)}
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            />
                        </div>
                    </div>
                </section>

                {/* Media */}
                <section className="rounded-[20px] border border-outline bg-surface p-6">
                    <h2 className="mb-4 text-sm font-bold text-ink-950">Recipe Images</h2>
                    <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Upload Cover Image (optional)
                            </label>
                            <input
                                type="file"
                                accept="image/*"
                                onChange={(e) =>
                                    setData('image_file', e.target.files?.[0] ?? null)
                                }
                                className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm text-ink-secondary"
                            />
                            {errors.image_file && (
                                <p className="text-xs text-semantic-error">{errors.image_file}</p>
                            )}
                        </div>
                        <div className="flex flex-col gap-1.5">
                            <label className="text-xs font-semibold text-ink-950">
                                Image URLs (one per line)
                            </label>
                            <textarea
                                rows={3}
                                value={data.image_urls_text}
                                onChange={(e) => setData('image_urls_text', e.target.value)}
                                placeholder="https://images.unsplash.com/..."
                                className="rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 outline-none focus:border-ink"
                            />
                        </div>
                    </div>
                </section>

                {/* Ingredients */}
                <section className="rounded-[20px] border border-outline bg-surface p-6">
                    <div className="mb-4 flex items-center justify-between">
                        <h2 className="text-sm font-bold text-ink-950">
                            Ingredients ({ingredients.length})
                        </h2>
                        <button
                            type="button"
                            onClick={() => setIngredients((prev) => [...prev, emptyIngredient()])}
                            className="cursor-pointer rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                        >
                            + Add Ingredient
                        </button>
                    </div>
                    <div className="flex flex-col gap-3">
                        {ingredients.map((item, idx) => (
                            <div
                                key={idx}
                                className="grid grid-cols-1 gap-2 rounded-[16px] border border-outline bg-canvas p-3 md:grid-cols-12"
                            >
                                <input
                                    type="text"
                                    placeholder="Name (EN)"
                                    value={item.name_en}
                                    onChange={(e) =>
                                        updateIngredient(idx, 'name_en', e.target.value)
                                    }
                                    className="rounded-[12px] border border-outline bg-surface px-3 py-2 text-sm md:col-span-3"
                                />
                                <input
                                    type="text"
                                    placeholder="Name (KM)"
                                    value={item.name_km}
                                    onChange={(e) =>
                                        updateIngredient(idx, 'name_km', e.target.value)
                                    }
                                    className="rounded-[12px] border border-outline bg-surface px-3 py-2 text-sm md:col-span-3"
                                />
                                <input
                                    type="text"
                                    placeholder="Qty"
                                    value={item.quantity}
                                    onChange={(e) =>
                                        updateIngredient(idx, 'quantity', e.target.value)
                                    }
                                    className="rounded-[12px] border border-outline bg-surface px-3 py-2 text-sm md:col-span-1"
                                />
                                <input
                                    type="text"
                                    placeholder="Unit (EN)"
                                    value={item.unit_en}
                                    onChange={(e) =>
                                        updateIngredient(idx, 'unit_en', e.target.value)
                                    }
                                    className="rounded-[12px] border border-outline bg-surface px-3 py-2 text-sm md:col-span-2"
                                />
                                <input
                                    type="text"
                                    placeholder="Unit (KM)"
                                    value={item.unit_km}
                                    onChange={(e) =>
                                        updateIngredient(idx, 'unit_km', e.target.value)
                                    }
                                    className="rounded-[12px] border border-outline bg-surface px-3 py-2 text-sm md:col-span-2"
                                />
                                <button
                                    type="button"
                                    onClick={() => removeIngredient(idx)}
                                    className="cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-2 py-2 text-xs font-semibold text-semantic-error hover:bg-red-50 md:col-span-1"
                                >
                                    Remove
                                </button>
                            </div>
                        ))}
                    </div>
                </section>

                {/* Cooking Steps */}
                <section className="rounded-[20px] border border-outline bg-surface p-6">
                    <div className="mb-4 flex items-center justify-between">
                        <h2 className="text-sm font-bold text-ink-950">
                            Cooking Steps ({steps.length})
                        </h2>
                        <button
                            type="button"
                            onClick={() =>
                                setSteps((prev) => [...prev, emptyStep(prev.length + 1)])
                            }
                            className="cursor-pointer rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                        >
                            + Add Step
                        </button>
                    </div>
                    <div className="flex flex-col gap-3">
                        {steps.map((step, idx) => (
                            <div
                                key={idx}
                                className="flex flex-col gap-2 rounded-[16px] border border-outline bg-canvas p-4"
                            >
                                <div className="flex items-center justify-between">
                                    <span className="inline-flex rounded-full bg-amber-soft px-2.5 py-0.5 text-xs font-bold text-culinary">
                                        Step {idx + 1}
                                    </span>
                                    <button
                                        type="button"
                                        onClick={() => removeStep(idx)}
                                        className="cursor-pointer text-xs font-semibold text-semantic-error hover:underline"
                                    >
                                        Remove
                                    </button>
                                </div>
                                <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                                    <textarea
                                        rows={2}
                                        placeholder="Instruction (English)"
                                        value={step.instruction_en}
                                        onChange={(e) =>
                                            updateStep(idx, 'instruction_en', e.target.value)
                                        }
                                        className="rounded-[12px] border border-outline bg-surface px-3.5 py-2 text-sm"
                                    />
                                    <textarea
                                        rows={2}
                                        placeholder="Instruction (Khmer)"
                                        value={step.instruction_km}
                                        onChange={(e) =>
                                            updateStep(idx, 'instruction_km', e.target.value)
                                        }
                                        className="rounded-[12px] border border-outline bg-surface px-3.5 py-2 text-sm"
                                    />
                                </div>
                            </div>
                        ))}
                    </div>
                </section>

                {/* Submit Bar */}
                <div className="flex items-center justify-end gap-3">
                    <Link
                        href="/admin/recipes"
                        className="rounded-[14px] border border-outline bg-surface px-5 py-2.5 text-sm font-semibold text-ink-950 hover:bg-surface-variant"
                    >
                        Cancel
                    </Link>
                    <button
                        type="submit"
                        disabled={processing}
                        className="cursor-pointer rounded-[14px] bg-ink px-6 py-2.5 text-sm font-semibold text-white transition hover:bg-ink-light disabled:opacity-60"
                    >
                        {processing ? 'Saving...' : isEdit ? 'Save Changes' : 'Create Recipe'}
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
