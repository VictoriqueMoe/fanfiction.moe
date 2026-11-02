import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    addGenre,
    createCategory,
    createChapter,
    createCharacter,
    createComment,
    createUniverse,
    createWork,
    deleteChapter,
    deleteComment,
    deleteWork,
    likeComment,
    passReadChallenge,
    unlikeComment,
    updateChapter,
    updateWork,
    uploadCover,
} from "../../api/endpoints/works";
import { queryKeys } from "../../api/queryKeys";
import type { CommentTarget } from "../../domain/comments";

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

    return useMutation({ mutationFn: deleteWork, onSuccess: () => refreshWorks(qc) });
}

export function useUploadCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadCover, onSuccess: () => refreshWorks(qc) });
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

export function useCreateCategory() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createCategory, onSuccess: () => refreshWorks(qc) });
}

export function useCreateUniverse() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createUniverse, onSuccess: () => refreshWorks(qc) });
}

export function useCreateCharacter() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createCharacter, onSuccess: () => refreshWorks(qc) });
}

export function useAddGenre() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: addGenre, onSuccess: () => refreshWorks(qc) });
}

function refreshComments(qc: QueryClient, workId: string): Promise<void> {
    return qc.invalidateQueries({ queryKey: queryKeys.works.detail(workId) });
}

export function useCreateComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: createComment,
        onSuccess: (_, create) => refreshComments(qc, create.target.workId),
    });
}

export type CommentAction = {
    target: CommentTarget;
    commentId: string;
};

export function useDeleteComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => deleteComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target.workId),
    });
}

export function useLikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => likeComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target.workId),
    });
}

export function useUnlikeComment() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: (action: CommentAction) => unlikeComment(action.target, action.commentId),
        onSuccess: (_, action) => refreshComments(qc, action.target.workId),
    });
}

export function usePassReadChallenge() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: passReadChallenge, onSuccess: () => refreshWorks(qc) });
}
