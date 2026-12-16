import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    addGenre,
    checkCategory,
    fandomForTitle,
    createChapter,
    createComment,
    createUniverse,
    createWork,
    deleteChapter,
    deleteComment,
    updateComment,
    deleteWork,
    dismissPendingCharacters,
    keptStoryImages,
    likeComment,
    linkFandom,
    forgetReading,
    markRead,
    markUnread,
    moveWorkOnProfile,
    passReadChallenge,
    recordReading,
    removeCover,
    unlikeComment,
    updateChapter,
    updateWork,
    uploadCover,
    uploadStoryImage,
} from "../../api/endpoints/works";
import { queryKeys } from "../../api/queryKeys";
import { type CommentTarget, commentOwner, withLike } from "../../domain/comments";
import type { CommentList, ReadingState, WorkDetail } from "../../types/api";

function refreshWorks(qc: QueryClient): Promise<void> {
    return qc.invalidateQueries({ queryKey: queryKeys.works.all });
}

export function useCreateWork() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createWork, onSuccess: () => refreshWorks(qc) });
}

export function useUpdateWork() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateWork, onSuccess: () => refreshWorks(qc) });
}

export function useDeleteWork() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: deleteWork,
        onSuccess: (_, id) => {
            qc.removeQueries({ queryKey: queryKeys.works.detail(id) });

            return refreshWorks(qc);
        },
    });
}

export function useUploadCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadCover, onSuccess: () => refreshWorks(qc) });
}

export function useRemoveCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeCover, onSuccess: () => refreshWorks(qc) });
}

export function useUploadStoryImage() {
    return useMutation({ mutationFn: uploadStoryImage });
}

export function useKeptStoryImages() {
    return useMutation({ mutationFn: keptStoryImages });
}

function storeReading(qc: QueryClient, workId: string, reading: ReadingState): Promise<unknown> {
    qc.setQueryData<WorkDetail>(queryKeys.works.detail(workId), work =>
        work === undefined
            ? work
            : { ...work, reading_progress: reading.chapter_number, read_through: reading.read_through },
    );

    return Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.works.reading() }),
        qc.invalidateQueries({ queryKey: queryKeys.works.listPrefix() }),
        qc.invalidateQueries({ queryKey: queryKeys.works.authorPrefix() }),
        qc.invalidateQueries({ queryKey: queryKeys.works.browse() }),
        qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
    ]);
}

export function useRecordReading() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: recordReading,
        onSuccess: (reading, change) => storeReading(qc, change.workId, reading),
    });
}

export function useMarkRead() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: markRead,
        onSuccess: (reading, change) => storeReading(qc, change.workId, reading),
    });
}

export function useMarkUnread() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: markUnread,
        onSuccess: (reading, change) => storeReading(qc, change.workId, reading),
    });
}

export function useForgetReading() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: forgetReading,
        onSuccess: (_, workId) => storeReading(qc, workId, { chapter_number: 0, read_through: 0 }),
    });
}

export function useCreateChapter() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createChapter, onSuccess: () => refreshWorks(qc) });
}

export function useUpdateChapter() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateChapter, onSuccess: () => refreshWorks(qc) });
}

export function useDeleteChapter() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteChapter, onSuccess: () => refreshWorks(qc) });
}

export function useMoveWorkOnProfile() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: moveWorkOnProfile,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.works.authorPrefix() }),
    });
}

export function useCheckCategory() {
    return useMutation({ mutationFn: checkCategory });
}

export function useFandomForTitle() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: fandomForTitle, onSuccess: () => refreshWorks(qc) });
}

export function useLinkFandom() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: linkFandom, onSuccess: () => refreshWorks(qc) });
}

export function useDismissPendingCharacters() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: dismissPendingCharacters,
        onSuccess: (_, workId) => qc.invalidateQueries({ queryKey: queryKeys.works.pendingCharacters(workId) }),
    });
}

export function useCreateUniverse() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createUniverse, onSuccess: () => refreshWorks(qc) });
}

export function useAddGenre() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: addGenre, onSuccess: () => refreshWorks(qc) });
}

async function refreshComments(qc: QueryClient, target: CommentTarget): Promise<void> {
    const refreshes = [qc.invalidateQueries({ queryKey: queryKeys.comments.owner(commentOwner(target)) })];
    if (target.kind === "story" || target.kind === "chapter") {
        refreshes.push(qc.invalidateQueries({ queryKey: queryKeys.works.detail(target.workId) }));
    }

    await Promise.all(refreshes);
}

export function useCreateComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: createComment,
        onSuccess: (_, create) => refreshComments(qc, create.target),
    });
}

export type CommentAction = {
    target: CommentTarget;
    commentId: string;
};

export type CommentEdit = CommentAction & {
    body: string;
};

export function useEditComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (edit: CommentEdit) => updateComment(edit.target, edit.commentId, edit.body),
        onSuccess: (_, edit) => refreshComments(qc, edit.target),
    });
}

export function useDeleteComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => deleteComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target),
    });
}

function storeLike(qc: QueryClient, like: CommentAction, liked: boolean): Promise<void> {
    const owner = commentOwner(like.target);
    qc.setQueriesData<CommentList>({ queryKey: queryKeys.comments.owner(owner) }, data =>
        withLike(data, like.commentId, liked),
    );

    return qc.invalidateQueries({ queryKey: queryKeys.comments.likersPrefix(owner) });
}

export function useLikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (like: CommentAction) => likeComment(like.target, like.commentId),
        onSuccess: (_, like) => storeLike(qc, like, true),
    });
}

export function useUnlikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (like: CommentAction) => unlikeComment(like.target, like.commentId),
        onSuccess: (_, like) => storeLike(qc, like, false),
    });
}

export function usePassReadChallenge() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: passReadChallenge,
        onSuccess: () =>
            Promise.all([
                refreshWorks(qc),
                qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
                qc.invalidateQueries({ queryKey: queryKeys.comments.likersAll }),
            ]),
    });
}
