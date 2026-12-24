import { router } from '@inertiajs/react';
import AdminLayout from '../../../layouts/AdminLayout';
import type { CommentItem } from '../../../types/admin';

type CommentsIndexProps = {
    comments: CommentItem[];
};

export default function CommentsIndex({ comments }: CommentsIndexProps) {
    function deleteComment(comment: CommentItem) {
        if (!window.confirm('Remove this comment?')) return;
        router.delete(`/admin/comments/${comment.id}`, { preserveScroll: true });
    }

    return (
        <AdminLayout
            title="Comments Moderation"
            subtitle={`${comments.length} recent community comments`}
        >
            <div className="overflow-hidden rounded-[20px] border border-outline bg-surface">
                {comments.length === 0 ? (
                    <div className="p-12 text-center text-sm text-ink-secondary">
                        No comments to moderate.
                    </div>
                ) : (
                    <div className="divide-y divide-surface-variant">
                        {comments.map((comment) => (
                            <div
                                key={comment.id}
                                className="flex items-start justify-between gap-4 px-6 py-4"
                            >
                                <div className="min-w-0">
                                    <div className="flex flex-wrap items-center gap-2 text-xs text-ink-secondary">
                                        <span className="font-semibold text-ink-950">
                                            {comment.author
                                                ? `${comment.author.first_name} ${comment.author.last_name}`.trim() ||
                                                  comment.author.email
                                                : 'Unknown User'}
                                        </span>
                                        <span>on</span>
                                        <span className="font-semibold text-culinary">
                                            {comment.recipe_title || `Recipe #${comment.recipe_id}`}
                                        </span>
                                        <span>· {comment.react_count} likes</span>
                                    </div>
                                    <p className="mt-1.5 text-sm text-ink-950">
                                        {comment.content}
                                    </p>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => deleteComment(comment)}
                                    className="shrink-0 cursor-pointer rounded-[12px] border border-semantic-error/30 bg-surface px-3 py-1.5 text-xs font-semibold text-semantic-error hover:bg-red-50"
                                >
                                    Remove
                                </button>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </AdminLayout>
    );
}
