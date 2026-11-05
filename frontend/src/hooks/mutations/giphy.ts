import { useMutation, useQueryClient } from "@tanstack/react-query";
import { addGifFavourite, removeGifFavourite } from "../../api/endpoints/giphy";
import { queryKeys } from "../../api/queryKeys";

export function useAddGifFavourite() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: addGifFavourite,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.giphy.favourites() }),
    });
}

export function useRemoveGifFavourite() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: removeGifFavourite,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.giphy.favourites() }),
    });
}
