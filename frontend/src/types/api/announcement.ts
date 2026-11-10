import type { UserResponse as UserSummary } from "./user";

export type Announcement = {
    id: string;
    author: UserSummary | null;
    title: string;
    body: string;
    excerpt: string;
    pinned: boolean;
    comment_count: number;
    created_at: string;
    updated_at: string;
};

export type AnnouncementList = {
    announcements: Announcement[];
    total: number;
    limit: number;
    offset: number;
};

export type LatestAnnouncement = {
    announcement: Announcement | null;
};

export type AnnouncementInput = {
    title: string;
    body: string;
};
