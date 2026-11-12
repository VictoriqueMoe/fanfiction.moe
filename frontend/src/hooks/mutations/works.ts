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
    likeComment,
    linkFandom,
    passReadChallenge,
    unlikeComment,
    updateChapter,
    updateWork,
    uploadCover,
    uploadStoryImage,
} from "../../api/endpoints/works";
import { queryKeys } from "../../api/queryKeys";
import { type CommentTarget, commentOwner } from "../../domain/comments";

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

export function useUploadStoryImage() {
    return useMutation({ mutationFn: uploadStoryImage });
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

export function useLikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => likeComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target),
    });
}

export function useUnlikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => unlikeComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target),
    });
}

export function usePassReadChallenge() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: passReadChallenge, onSuccess: () => refreshWorks(qc) });
}
