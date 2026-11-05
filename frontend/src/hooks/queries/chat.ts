import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { getChatRoom, getChatUnread, listChatMessages, listChatRooms, resolveDM } from "../../api/endpoints/chat";
import { queryKeys } from "../../api/queryKeys";
import { olderCursor, threadOf } from "../../domain/chat";

export const CHAT_PAGE_SIZE = 40;

export function useChatRooms(enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.chat.rooms(),
        queryFn: listChatRooms,
        enabled,
    });

    return { rooms: q.data?.rooms ?? [], loading: q.isLoading, error: q.error };
}

export function useChatRoom(roomId: string) {
    const q = useQuery({
        queryKey: queryKeys.chat.room(roomId),
        queryFn: () => getChatRoom(roomId),
        enabled: roomId !== "",
        retry: false,
    });

    return { room: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useChatMessages(roomId: string) {
    const q = useInfiniteQuery({
        queryKey: queryKeys.chat.messages(roomId),
        queryFn: ({ pageParam }) => listChatMessages(roomId, pageParam, CHAT_PAGE_SIZE),
        initialPageParam: "",
        getNextPageParam: page => olderCursor(page),
        enabled: roomId !== "",
        staleTime: Number.POSITIVE_INFINITY,
    });

    return {
        messages: threadOf(q.data),
        loading: q.isLoading,
        error: q.error,
        hasOlder: q.hasNextPage,
        loadingOlder: q.isFetchingNextPage,
        loadOlder: q.fetchNextPage,
    };
}

export function useChatUnread(enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.chat.unread(),
        queryFn: getChatUnread,
        enabled,
        staleTime: Number.POSITIVE_INFINITY,
    });

    return { count: q.data?.count ?? 0 };
}

export function useResolveDM(recipientId: string) {
    const q = useQuery({
        queryKey: queryKeys.chat.resolve(recipientId),
        queryFn: () => resolveDM(recipientId),
        enabled: recipientId !== "",
        retry: false,
    });

    return { resolved: q.data ?? null, loading: q.isLoading, error: q.error };
}
