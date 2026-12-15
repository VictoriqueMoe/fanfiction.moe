import { keepPreviousData, useQueries, useQuery } from "@tanstack/react-query";
import {
    browse,
    getCategory,
    getChapter,
    getChapterRef,
    getPendingCharacters,
    getWork,
    listAuthorWorks,
    listInspiredWorks,
    listCharacters,
    listCommentLikers,
    listComments,
    listGenres,
    listLanguages,
    listReading,
    listReadingShelf,
    listWorks,
    mediaTypeCategories,
    myCategories,
    myCharactersWithoutFandom,
    myUniverses,
    suggestTags,
} from "../../api/endpoints/works";
import { queryKeys } from "../../api/queryKeys";
import { type CommentTarget, commentOwner, commentScope } from "../../domain/comments";
import type { AuthorWorksQuery, MediaTypeCategoriesQuery, PageQuery, ReadingShelf } from "../../types/api";
import { useDebouncedValue } from "../useDebouncedValue";
import { MIN_QUERY_LENGTH, SEARCH_DEBOUNCE_MS } from "./search";

export const COMMENTS_PAGE_SIZE = 20;

const STATIC_LIST_STALE_MS = 60 * 60 * 1000;

export function useBrowse() {
    const query = useQuery({ queryKey: queryKeys.works.browse(), queryFn: () => browse() });

    return { browse: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useMediaTypeCategories(slug: string, filters: MediaTypeCategoriesQuery) {
    const query = useQuery({
        queryKey: queryKeys.works.mediaType(slug, filters),
        queryFn: () => mediaTypeCategories(slug, filters),
        enabled: slug !== "",
        placeholderData: (previous, previousQuery) => (previousQuery?.queryKey[2] === slug ? previous : undefined),
    });

    return {
        listing: query.data ?? null,
        loading: query.isLoading,
        placeholder: query.isPlaceholderData,
        error: query.error,
        refetch: query.refetch,
    };
}

export function useCategory(id: string) {
    const query = useQuery({
        queryKey: queryKeys.works.category(id),
        queryFn: () => getCategory(id),
        enabled: id !== "",
    });

    return { category: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useCategories(ids: readonly string[]) {
    const queries = useQueries({
        queries: ids.map(id => ({ queryKey: queryKeys.works.category(id), queryFn: () => getCategory(id) })),
    });

    return { categories: queries.flatMap(query => (query.data === undefined ? [] : [query.data])) };
}

export function usePendingCharacters(workId: string) {
    const query = useQuery({
        queryKey: queryKeys.works.pendingCharacters(workId),
        queryFn: () => getPendingCharacters(workId),
        enabled: workId !== "",
    });

    return { names: query.data?.names ?? [], error: query.error };
}

export function useMyUniverses(enabled: boolean) {
    const query = useQuery({ queryKey: queryKeys.works.universes(), queryFn: () => myUniverses(), enabled });

    return { universes: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useMyCategories(limit: number) {
    const query = useQuery({ queryKey: queryKeys.works.myCategories(limit), queryFn: () => myCategories(limit) });

    return { categories: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useMyCharactersWithoutFandom(enabled: boolean) {
    const query = useQuery({
        queryKey: queryKeys.works.charactersWithoutFandom(),
        queryFn: () => myCharactersWithoutFandom(),
        enabled,
    });

    return { characters: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useReadingList(enabled: boolean) {
    const query = useQuery({ queryKey: queryKeys.works.reading(), queryFn: () => listReading(), enabled });

    return { reading: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useReadingShelf(shelf: ReadingShelf, page: PageQuery) {
    const query = useQuery({
        queryKey: queryKeys.works.readingShelf(shelf, page),
        queryFn: () => listReadingShelf(shelf, page),
        placeholderData: keepPreviousData,
    });

    return { list: query.data ?? null, loading: query.isLoading, error: query.error };
}

export function useCharacters(categoryIds: readonly string[]) {
    const query = useQuery({
        queryKey: queryKeys.works.characters(categoryIds),
        queryFn: () => listCharacters(categoryIds),
        enabled: categoryIds.length > 0,
    });

    return {
        characters: categoryIds.length === 0 ? [] : (query.data ?? []),
        loading: query.isLoading,
        error: query.error,
    };
}

export function useWorkList(search: string, enabled = true) {
    const query = useQuery({
        queryKey: queryKeys.works.list(search),
        queryFn: () => listWorks(search),
        placeholderData: keepPreviousData,
        enabled,
    });

    return {
        list: query.data ?? null,
        loading: query.isLoading,
        fetching: query.isFetching,
        error: query.error,
        refetch: query.refetch,
    };
}

export function useInspiredWorks(workId: string, page: PageQuery) {
    const query = useQuery({
        queryKey: queryKeys.works.inspired(workId, page),
        queryFn: () => listInspiredWorks(workId, page),
        enabled: workId !== "",
        placeholderData: keepPreviousData,
    });

    return { list: query.data ?? null, error: query.error };
}

export function useAuthorWorks(username: string, page: AuthorWorksQuery) {
    const query = useQuery({
        queryKey: queryKeys.works.author(username, page),
        queryFn: () => listAuthorWorks(username, page),
        enabled: username !== "",
        placeholderData: keepPreviousData,
    });

    return {
        list: query.data ?? null,
        loading: query.isLoading,
        placeholder: query.isPlaceholderData,
        error: query.error,
        refetch: query.refetch,
    };
}

export function useWork(id: string) {
    const query = useQuery({ queryKey: queryKeys.works.detail(id), queryFn: () => getWork(id), enabled: id !== "" });

    return { work: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useChapter(id: string, chapterNumber: number) {
    const query = useQuery({
        queryKey: queryKeys.works.chapter(id, chapterNumber),
        queryFn: () => getChapter(id, chapterNumber),
        enabled: id !== "" && chapterNumber > 0,
    });

    return { chapter: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useWorkComments(target: CommentTarget, offset: number) {
    const query = useQuery({
        queryKey: queryKeys.comments.thread(commentOwner(target), commentScope(target), offset),
        queryFn: () => listComments(target, offset, COMMENTS_PAGE_SIZE),
        placeholderData: keepPreviousData,
    });

    return { comments: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useCommentLikers(target: CommentTarget, commentId: string, page: PageQuery, enabled: boolean) {
    const query = useQuery({
        queryKey: queryKeys.comments.likers(commentOwner(target), commentId, page),
        queryFn: () => listCommentLikers(target, commentId, page),
        enabled,
        placeholderData: keepPreviousData,
    });

    return { list: query.data ?? null, error: query.error };
}

export function useChapterRef(chapterId: string) {
    const query = useQuery({
        queryKey: queryKeys.works.chapterRef(chapterId),
        queryFn: () => getChapterRef(chapterId),
        enabled: chapterId !== "",
    });

    return { ref: query.data ?? null, loading: query.isLoading, error: query.error };
}

export function useLanguages() {
    const query = useQuery({
        queryKey: queryKeys.works.languages(),
        queryFn: () => listLanguages(),
        staleTime: STATIC_LIST_STALE_MS,
    });

    return { languages: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useGenres() {
    const query = useQuery({
        queryKey: queryKeys.works.genres(),
        queryFn: () => listGenres(),
        staleTime: STATIC_LIST_STALE_MS,
    });

    return { genres: query.data ?? [], loading: query.isLoading, error: query.error };
}

export function useTagSuggestions(search: string, limit: number) {
    const trimmed = useDebouncedValue(search.trim(), SEARCH_DEBOUNCE_MS);
    const query = useQuery({
        queryKey: queryKeys.works.tags(trimmed, limit),
        queryFn: () => suggestTags(trimmed, limit),
        enabled: trimmed.length >= MIN_QUERY_LENGTH,
        placeholderData: keepPreviousData,
        staleTime: 30_000,
    });

    return { tags: trimmed.length >= MIN_QUERY_LENGTH ? (query.data ?? []) : [], error: query.error };
}
