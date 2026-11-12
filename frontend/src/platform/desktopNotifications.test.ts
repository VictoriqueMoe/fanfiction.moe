import { afterEach, describe, expect, it, vi } from "vitest";
import type { AppNotification } from "../types/api";
import { askNotificationPermission, showDesktopNotification } from "./desktopNotifications";

const comment: AppNotification = {
    id: 7,
    type: "fanfic_commented",
    reference_id: "story-1",
    reference_type: "fanfic_comment:comment-9",
    actor: { id: "user-1", username: "ange", display_name: "Ange" },
    message: "Loved chapter two",
    read: false,
    created_at: "2026-11-10T12:00:00Z",
    count: 1,
};

function stubNotification(permission: NotificationPermission) {
    const shown: { title: string; options?: NotificationOptions }[] = [];
    const requestPermission = vi.fn(() => Promise.resolve<NotificationPermission>("granted"));

    class FakeNotification {
        static permission = permission;
        static requestPermission = requestPermission;
        onclick: (() => void) | null = null;

        constructor(title: string, options?: NotificationOptions) {
            shown.push({ title, options });
        }

        close() {
            return undefined;
        }
    }

    vi.stubGlobal("Notification", FakeNotification);

    return { shown, requestPermission };
}

afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

describe("showDesktopNotification", () => {
    it("pops up a new notification while the reader is in another tab", () => {
        // given
        const { shown } = stubNotification("granted");
        vi.spyOn(document, "hasFocus").mockReturnValue(false);

        // when
        showDesktopNotification(comment);

        // then
        expect(shown).toEqual([
            {
                title: "Ange commented on your story",
                options: {
                    body: "Loved chapter two",
                    icon: "/favicon/android-chrome-192x192.png",
                    tag: "notification-7-1",
                },
            },
        ]);
    });

    it("stays quiet while the reader is looking at the site", () => {
        // given
        const { shown } = stubNotification("granted");
        vi.spyOn(document, "hasFocus").mockReturnValue(true);

        // when
        showDesktopNotification(comment);

        // then
        expect(shown).toEqual([]);
    });

    it("stays quiet when the reader has not allowed notifications", () => {
        // given
        const { shown } = stubNotification("denied");
        vi.spyOn(document, "hasFocus").mockReturnValue(false);

        // when
        showDesktopNotification(comment);

        // then
        expect(shown).toEqual([]);
    });
});

describe("askNotificationPermission", () => {
    it("asks a browser that has not been asked yet", () => {
        // given
        const { requestPermission } = stubNotification("default");

        // when
        askNotificationPermission();

        // then
        expect(requestPermission).toHaveBeenCalledOnce();
    });

    it("does not ask again once the reader has answered", () => {
        // given
        const { requestPermission } = stubNotification("denied");

        // when
        askNotificationPermission();

        // then
        expect(requestPermission).not.toHaveBeenCalled();
    });
});
