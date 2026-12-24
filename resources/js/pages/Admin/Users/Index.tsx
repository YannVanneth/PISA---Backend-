import { router, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { SharedPageProps, UserResource } from '../../../types/admin';

type UsersIndexProps = {
    users: UserResource[];
    filters: {
        q?: string;
    };
};

export default function UsersIndex({ users, filters }: UsersIndexProps) {
    const currentUser = usePage<SharedPageProps>().props.auth?.user;
    const [q, setQ] = useState(filters.q ?? '');

    function search(event: FormEvent) {
        event.preventDefault();
        router.get(
            '/admin/users',
            { q: q.trim() || undefined },
            { preserveState: true, replace: true },
        );
    }

    function toggleVerified(user: UserResource) {
        router.patch(
            `/admin/users/${user.id}`,
            { is_verified: !user.is_verified },
            { preserveScroll: true },
        );
    }

    function deleteUser(user: UserResource) {
        if (!window.confirm(`Delete user "${user.email}"?`)) return;
        router.delete(`/admin/users/${user.id}`, { preserveScroll: true });
    }

    return (
        <AdminLayout title="Users" subtitle={`${users.length} registered accounts`}>
            <form
                onSubmit={search}
                className="mb-6 flex items-center gap-3 rounded-[20px] border border-outline bg-surface p-4"
            >
                <input
                    type="search"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    placeholder="Search by name or email..."
                    className="flex-1 rounded-[14px] border border-outline bg-surface px-4 py-2.5 text-sm text-ink-950 placeholder:text-ink-muted outline-none focus:border-ink"
                />
                <button
                    type="submit"
                    className="cursor-pointer rounded-[14px] bg-ink px-5 py-2.5 text-sm font-semibold text-white hover:bg-ink-light"
                >
                    Search
                </button>
            </form>

            <div className="overflow-hidden rounded-[20px] border border-outline bg-surface">
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-outline bg-canvas text-xs font-semibold text-ink-secondary uppercase">
                            <tr>
                                <th className="px-5 py-3.5">User</th>
                                <th className="px-5 py-3.5">Email</th>
                                <th className="px-5 py-3.5">Status</th>
                                <th className="px-5 py-3.5 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-surface-variant">
                            {users.length === 0 ? (
                                <tr>
                                    <td
                                        colSpan={4}
                                        className="px-5 py-12 text-center text-ink-secondary"
                                    >
                                        No users found.
                                    </td>
                                </tr>
                            ) : (
                                users.map((user) => {
                                    const isSelf = currentUser?.id === user.id;
                                    const fullName =
                                        `${user.first_name} ${user.last_name}`.trim() || '—';
                                    return (
                                        <tr key={user.id} className="hover:bg-canvas/70">
                                            <td className="px-5 py-3.5 font-semibold text-ink-950">
                                                {fullName}
                                                {isSelf && (
                                                    <span className="ml-2 rounded-full bg-surface-variant px-2.5 py-0.5 text-xs font-medium text-ink-secondary">
                                                        You
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-5 py-3.5 text-ink-secondary">
                                                {user.email}
                                            </td>
                                            <td className="px-5 py-3.5">
                                                <span
                                                    className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                                                        user.is_verified
                                                            ? 'bg-emerald-50 text-semantic-success'
                                                            : 'bg-amber-soft text-culinary'
                                                    }`}
                                                >
                                                    {user.is_verified ? 'Verified' : 'Unverified'}
                                                </span>
                                            </td>
                                            <td className="px-5 py-3.5 text-right">
                                                <div className="inline-flex items-center gap-2">
                                                    <button
                                                        type="button"
                                                        onClick={() => toggleVerified(user)}
                                                        className="cursor-pointer rounded-[12px] border border-outline bg-surface px-3 py-1.5 text-xs font-semibold text-ink-950 hover:bg-surface-variant"
                                                    >
                                                        {user.is_verified ? 'Unverify' : 'Verify'}
                                                    </button>
                                                    {!isSelf && (
                                                        <button
                                                            type="button"
                                                            onClick={() => deleteUser(user)}
                                                            className="cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-3 py-1.5 text-xs font-semibold text-semantic-error hover:bg-red-50"
                                                        >
                                                            Delete
                                                        </button>
                                                    )}
                                                </div>
                                            </td>
                                        </tr>
                                    );
                                })
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </AdminLayout>
    );
}
