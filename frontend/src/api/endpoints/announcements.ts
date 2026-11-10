import type {
    Announcement,
    AnnouncementInput,
    AnnouncementList,
    CreatedId,
    LatestAnnouncement,
    PageQuery,
} from "../../types/api";
import { apiDelete, apiFetch, apiPost, apiPut, buildQueryString } from "../client";

export type AnnouncementUpdate = {
    id: string;
    input: AnnouncementInput;
};

export type AnnouncementPin = {
    id: string;
    pinned: boolean;
};

export function listAnnouncements(query: PageQuery): Promise<AnnouncementList> {
    return apiFetch<AnnouncementList>(`/announcements${buildQueryString(query)}`);
}

export function getLatestAnnouncement(): Promise<LatestAnnouncement> {
    return apiFetch<LatestAnnouncement>("/announcements/latest");
}

export function getAnnouncement(id: string): Promise<Announcement> {
    return apiFetch<Announcement>(`/announcements/${id}`);
}

export function createAnnouncement(input: AnnouncementInput): Promise<CreatedId> {
    return apiPost<CreatedId>("/admin/announcements", input);
}

export function updateAnnouncement({ id, input }: AnnouncementUpdate): Promise<void> {
    return apiPut<void>(`/admin/announcements/${id}`, input);
}

export function pinAnnouncement({ id, pinned }: AnnouncementPin): Promise<void> {
    return apiPut<void>(`/admin/announcements/${id}/pin`, { pinned });
}

export function deleteAnnouncement(id: string): Promise<void> {
    return apiDelete<void>(`/admin/announcements/${id}`);
}
