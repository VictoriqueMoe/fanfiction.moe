export const queryKeys = {
    auth: {
        siteInfo: () => ["site-info"] as const,
        session: () => ["auth", "session"] as const,
        twoFactor: () => ["auth", "two-factor"] as const,
    },
    admin: {
        all: ["admin"] as const,
        users: (search: string, offset: number) => ["admin", "users", search, offset] as const,
        user: (id: string) => ["admin", "user", id] as const,
        userAuditLog: (id: string, offset: number) => ["admin", "user", id, "audit-log", offset] as const,
        auditLog: (action: string, offset: number) => ["admin", "audit-log", action, offset] as const,
        settings: () => ["admin", "settings"] as const,
        invites: (offset: number) => ["admin", "invites", offset] as const,
        permissions: () => ["admin", "permissions"] as const,
    },
    search: {
        quick: (query: string, types: string) => ["search", "quick", query, types] as const,
        full: (query: string, types: string, parents: string, limit: number, offset: number) =>
            ["search", "full", query, types, parents, limit, offset] as const,
    },
    works: {
        all: ["works"] as const,
        browse: () => ["works", "browse"] as const,
        mediaType: (slug: string) => ["works", "media-type", slug] as const,
        category: (id: string) => ["works", "category", id] as const,
        universes: () => ["works", "my-universes"] as const,
        reading: () => ["works", "my-reading"] as const,
        characters: (categoryIds: readonly string[]) => ["works", "characters", ...categoryIds] as const,
        character: (id: string) => ["works", "character", id] as const,
        list: (query: string) => ["works", "list", query] as const,
        author: (userId: string, offset: number) => ["works", "author", userId, offset] as const,
        detail: (id: string) => ["works", "detail", id] as const,
        chapter: (id: string, chapterNumber: number) => ["works", "detail", id, "chapter", chapterNumber] as const,
        comments: (id: string, scope: string, offset: number) =>
            ["works", "detail", id, "comments", scope, offset] as const,
        chapterPlace: (chapterId: string) => ["works", "chapter-place", chapterId] as const,
        languages: () => ["works", "languages"] as const,
        genres: () => ["works", "genres"] as const,
    },
    notifications: {
        all: ["notifications"] as const,
        lists: () => ["notifications", "list"] as const,
        list: (offset: number) => ["notifications", "list", offset] as const,
        unread: () => ["notifications", "unread"] as const,
    },
};
