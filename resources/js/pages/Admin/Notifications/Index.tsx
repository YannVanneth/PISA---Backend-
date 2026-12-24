import { Form, router } from '@inertiajs/react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { NotificationItem, UserResource } from '../../../types/admin';

type NotificationsIndexProps = {
    notifications: NotificationItem[];
    users: UserResource[];
};

export default function NotificationsIndex({
    notifications,
    users,
}: NotificationsIndexProps) {
    function deleteNotification(item: NotificationItem) {
        if (!window.confirm('Delete this notification?')) return;
        router.delete(`/admin/notifications/${item.id}`, { preserveScroll: true });
    }

    return (
        <AdminLayout
            title="Notifications"
            subtitle="Send announcements to all PISA users or target a specific account."
        >
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                {/* Send Broadcast Form */}
                <section className="h-fit rounded-[20px] border border-outline bg-surface p-6">
                    <h2 className="mb-4 text-sm font-bold text-ink-950">Send Notification</h2>
                    <Form
                        action="/admin/notifications"
                        method="post"
                        resetOnSuccess
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Recipient
                                    </label>
                                    <select
                                        name="user_id"
                                        defaultValue=""
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    >
                                        <option value="">All users ({users.length})</option>
                                        {users.map((u) => (
                                            <option key={u.id} value={u.id}>
                                                {u.email}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Type
                                    </label>
                                    <select
                                        name="type"
                                        defaultValue="announcement"
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    >
                                        <option value="announcement">Announcement</option>
                                        <option value="general">General</option>
                                        <option value="reply">Reply</option>
                                        <option value="like">Like</option>
                                    </select>
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Title *
                                    </label>
                                    <input
                                        type="text"
                                        name="title"
                                        required
                                        placeholder="New Khmer Recipe Added!"
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    />
                                    {errors.title && (
                                        <p className="text-xs text-semantic-error">
                                            {errors.title}
                                        </p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label className="text-xs font-semibold text-ink-950">
                                        Message *
                                    </label>
                                    <textarea
                                        name="message"
                                        rows={3}
                                        required
                                        placeholder="Check out our latest traditional dish..."
                                        className="rounded-[14px] border border-outline bg-surface px-3.5 py-2.5 text-sm outline-none focus:border-ink"
                                    />
                                    {errors.message && (
                                        <p className="text-xs text-semantic-error">
                                            {errors.message}
                                        </p>
                                    )}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-[14px] bg-ink px-4 py-2.5 text-sm font-semibold text-white hover:bg-ink-light disabled:opacity-60"
                                >
                                    {processing ? 'Sending...' : 'Send Notification'}
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                {/* Sent Notifications History */}
                <section className="overflow-hidden rounded-[20px] border border-outline bg-surface lg:col-span-2">
                    <div className="border-b border-outline px-6 py-4">
                        <h2 className="text-sm font-bold text-ink-950">
                            Recent Notifications ({notifications.length})
                        </h2>
                    </div>
                    {notifications.length === 0 ? (
                        <div className="p-8 text-center text-sm text-ink-secondary">
                            No notifications sent yet.
                        </div>
                    ) : (
                        <div className="divide-y divide-surface-variant">
                            {notifications.map((item) => (
                                <div
                                    key={item.id}
                                    className="flex items-start justify-between gap-4 px-6 py-4"
                                >
                                    <div className="min-w-0">
                                        <div className="flex items-center gap-2">
                                            <span className="rounded-full bg-amber-soft px-2.5 py-0.5 text-xs font-semibold text-culinary">
                                                {item.type}
                                            </span>
                                            <span className="text-xs text-ink-secondary">
                                                {item.user_email || 'User'} · {item.date}{' '}
                                                {item.time}
                                            </span>
                                        </div>
                                        <p className="mt-1 text-sm font-semibold text-ink-950">
                                            {item.title}
                                        </p>
                                        <p className="mt-0.5 text-sm text-ink-secondary">
                                            {item.message}
                                        </p>
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => deleteNotification(item)}
                                        className="shrink-0 cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-3 py-1.5 text-xs font-semibold text-semantic-error hover:bg-red-50"
                                    >
                                        Delete
                                    </button>
                                </div>
                            ))}
                        </div>
                    )}
                </section>
            </div>
        </AdminLayout>
    );
}
