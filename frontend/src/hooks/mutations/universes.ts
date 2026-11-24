import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    createLorePage,
    deleteCharacter,
    deleteLorePage,
    deleteUniverse,
    makeCharacterCanon,
    removeUniverseCover,
    reorderLore,
    setCharacterRelationships,
    updateCharacterProfile,
    updateLorePage,
    updateUniverse,
    uploadCharacterImage,
    uploadUniverseCover,
} from "../../api/endpoints/universes";
import { queryKeys } from "../../api/queryKeys";

async function refreshUniverses(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.universes.all }),
        qc.invalidateQueries({ queryKey: queryKeys.works.all }),
    ]);
}

export function useUpdateUniverse() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateUniverse, onSuccess: () => refreshUniverses(qc) });
}

export function useUploadUniverseCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadUniverseCover, onSuccess: () => refreshUniverses(qc) });
}

export function useRemoveUniverseCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeUniverseCover, onSuccess: () => refreshUniverses(qc) });
}

export function useDeleteUniverse() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteUniverse, onSuccess: () => refreshUniverses(qc) });
}

export function useCreateLorePage() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createLorePage, onSuccess: () => refreshUniverses(qc) });
}

export function useUpdateLorePage() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateLorePage, onSuccess: () => refreshUniverses(qc) });
}

export function useDeleteLorePage() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteLorePage, onSuccess: () => refreshUniverses(qc) });
}

export function useReorderLore() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: reorderLore, onSuccess: () => refreshUniverses(qc) });
}

export function useUpdateCharacterProfile() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateCharacterProfile, onSuccess: () => refreshUniverses(qc) });
}

export function useDeleteCharacter() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteCharacter, onSuccess: () => refreshUniverses(qc) });
}

export function useUploadCharacterImage() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadCharacterImage, onSuccess: () => refreshUniverses(qc) });
}

export function useSetCharacterRelationships() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: setCharacterRelationships, onSuccess: () => refreshUniverses(qc) });
}

export function useMakeCharacterCanon() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: makeCharacterCanon, onSuccess: () => refreshUniverses(qc) });
}
