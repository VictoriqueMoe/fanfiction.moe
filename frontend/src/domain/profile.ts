import type { DMsFrom, ProfileTab, UpdateProfileRequest, UserProfile, UserStats } from "../types/api";

export type ProfileTabInfo = {
    tab: ProfileTab;
    label: string;
    stat: keyof UserStats;
};

export type ProfileLink = {
    label: string;
    text: string;
    href: string | null;
};

export const PROFILE_TABS: readonly ProfileTabInfo[] = [
    { tab: "stories", label: "Stories", stat: "story_count" },
    { tab: "series", label: "Series", stat: "series_count" },
    { tab: "bookmarks", label: "Bookmarks", stat: "bookmark_count" },
    { tab: "universes", label: "Universes", stat: "universe_count" },
];

export const DMS_FROM_LABELS: Readonly<Record<DMsFrom, string>> = {
    everyone: "Any member",
    following: "Only people I follow",
    nobody: "Nobody",
};

export const MAX_PRONOUN_LENGTH = 10;

const TUMBLR_BLOG = /^[a-z0-9-]{1,32}$/i;

export function profileHref(username: string, tab?: ProfileTab): string {
    const base = `/users/${encodeURIComponent(username)}`;

    return tab === undefined ? base : `${base}/${tab}`;
}

export function isProfileTab(value: string | undefined): value is ProfileTab {
    return PROFILE_TABS.some(info => info.tab === value);
}

export function pronounsLine(profile: Pick<UserProfile, "pronoun_subject" | "pronoun_possessive">): string {
    return [profile.pronoun_subject.trim(), profile.pronoun_possessive.trim()].filter(part => part !== "").join("/");
}

function handle(raw: string): string {
    return raw.trim().replace(/^@+/, "");
}

export function isWebAddress(raw: string): boolean {
    try {
        const url = new URL(raw);

        return (url.protocol === "https:" || url.protocol === "http:") && url.hostname !== "";
    } catch {
        return false;
    }
}

export function profileLinks(profile: UserProfile): ProfileLink[] {
    const links: ProfileLink[] = [];

    if (profile.website.trim() !== "" && isWebAddress(profile.website.trim())) {
        const website = profile.website.trim();
        links.push({ label: "Website", text: new URL(website).hostname, href: website });
    }

    const bluesky = handle(profile.social_bluesky);
    if (bluesky !== "") {
        links.push({
            label: "Bluesky",
            text: `@${bluesky}`,
            href: `https://bsky.app/profile/${encodeURIComponent(bluesky)}`,
        });
    }

    const tumblr = handle(profile.social_tumblr);
    if (tumblr !== "") {
        links.push({
            label: "Tumblr",
            text: tumblr,
            href: TUMBLR_BLOG.test(tumblr) ? `https://${tumblr.toLowerCase()}.tumblr.com` : null,
        });
    }

    const twitter = handle(profile.social_twitter);
    if (twitter !== "") {
        links.push({ label: "X", text: `@${twitter}`, href: `https://x.com/${encodeURIComponent(twitter)}` });
    }

    const github = handle(profile.social_github);
    if (github !== "") {
        links.push({ label: "GitHub", text: github, href: `https://github.com/${encodeURIComponent(github)}` });
    }

    const discord = handle(profile.social_discord);
    if (discord !== "") {
        links.push({ label: "Discord", text: discord, href: null });
    }

    if (profile.email_public && profile.email !== undefined && profile.email !== "") {
        links.push({ label: "Email", text: profile.email, href: `mailto:${profile.email}` });
    }

    return links;
}

const monthFormat = new Intl.DateTimeFormat("en-GB", { month: "long", year: "numeric" });

export function memberSince(createdAt: string | undefined): string {
    if (createdAt === undefined || createdAt === "") {
        return "";
    }

    const date = new Date(createdAt);
    if (Number.isNaN(date.getTime())) {
        return "";
    }

    return monthFormat.format(date);
}

export function profileRequest(profile: UserProfile): UpdateProfileRequest {
    return {
        display_name: profile.display_name,
        bio: profile.bio,
        banner_position: profile.banner_position,
        pronoun_subject: profile.pronoun_subject,
        pronoun_possessive: profile.pronoun_possessive,
        social_twitter: profile.social_twitter,
        social_discord: profile.social_discord,
        social_tumblr: profile.social_tumblr,
        social_github: profile.social_github,
        social_bluesky: profile.social_bluesky,
        website: profile.website,
        email_public: profile.email_public,
        email_notifications: profile.private?.email_notifications ?? true,
        default_profile_tab: profile.private?.default_profile_tab ?? "stories",
        dms_from: profile.dms_from,
    };
}

export function canWriteLetter(profile: Pick<UserProfile, "dms_from">): boolean {
    return profile.dms_from !== "nobody";
}
