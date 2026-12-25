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

const ADULT_AGE = 18;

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

export const MAX_GENDER_LENGTH = 30;

export type GenderChoice = "Prefer not to say" | "Male" | "Female" | "Custom";

export const GENDER_OPTIONS: readonly GenderChoice[] = ["Prefer not to say", "Male", "Female", "Custom"];

export type Pronouns = Pick<UpdateProfileRequest, "pronoun_subject" | "pronoun_possessive">;

export type DerivedGender = {
    choice: GenderChoice;
    custom: string;
};

export const PRONOUN_DEFAULTS: Readonly<Record<GenderChoice, Pronouns>> = {
    "Prefer not to say": { pronoun_subject: "", pronoun_possessive: "" },
    Male: { pronoun_subject: "he", pronoun_possessive: "his" },
    Female: { pronoun_subject: "she", pronoun_possessive: "her" },
    Custom: { pronoun_subject: "", pronoun_possessive: "" },
};

export function deriveGender(stored: string): DerivedGender {
    const gender = stored.trim();
    if (gender === "") {
        return { choice: "Prefer not to say", custom: "" };
    }

    const preset = GENDER_OPTIONS.find(option => option !== "Custom" && option === gender);
    if (preset !== undefined) {
        return { choice: preset, custom: "" };
    }

    return { choice: "Custom", custom: gender };
}

export function storedGender(choice: GenderChoice, custom: string): string {
    if (choice === "Custom") {
        return custom.trim();
    }

    return choice === "Prefer not to say" ? "" : choice;
}

export function hasCustomPronouns(
    profile: Pick<UserProfile, "gender" | "pronoun_subject" | "pronoun_possessive">,
): boolean {
    const defaults = PRONOUN_DEFAULTS[deriveGender(profile.gender).choice];

    return (
        profile.pronoun_subject.trim() !== defaults.pronoun_subject ||
        profile.pronoun_possessive.trim() !== defaults.pronoun_possessive
    );
}

export function identityLine(profile: Pick<UserProfile, "gender" | "pronoun_subject" | "pronoun_possessive">): string {
    return [profile.gender.trim(), pronounsLine(profile)].filter(part => part !== "").join(" · ");
}

const TUMBLR_BLOG = /^[a-z0-9-]{1,32}$/i;
const FEDIVERSE_HANDLE = /^([a-z0-9_.-]+)@((?:[a-z0-9-]+\.)+[a-z0-9-]{2,})$/i;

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

function fediverseLink(raw: string): ProfileLink | null {
    const written = raw.trim();
    if (isWebAddress(written)) {
        const url = new URL(written);

        return { label: "Fediverse", text: `${url.hostname}${url.pathname.replace(/\/+$/, "")}`, href: written };
    }

    const name = handle(written);
    if (name === "") {
        return null;
    }

    const parts = FEDIVERSE_HANDLE.exec(name);
    if (parts === null) {
        return { label: "Fediverse", text: name, href: null };
    }

    return { label: "Fediverse", text: `@${name}`, href: `https://${parts[2].toLowerCase()}/@${parts[1]}` };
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

    const fediverse = fediverseLink(profile.social_fediverse);
    if (fediverse !== null) {
        links.push(fediverse);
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
        gender: profile.gender,
        pronoun_subject: profile.pronoun_subject,
        pronoun_possessive: profile.pronoun_possessive,
        social_twitter: profile.social_twitter,
        social_discord: profile.social_discord,
        social_tumblr: profile.social_tumblr,
        social_github: profile.social_github,
        social_bluesky: profile.social_bluesky,
        social_fediverse: profile.social_fediverse,
        website: profile.website,
        email_public: profile.email_public,
        email_notifications: profile.private?.email_notifications ?? true,
        default_profile_tab: profile.private?.default_profile_tab ?? "stories",
        dms_from: profile.dms_from,
        hide_mature: profile.private?.hide_mature ?? false,
        dob: profile.dob ?? "",
        dob_public: profile.dob_public ?? false,
        allow_kudos: profile.private?.allow_kudos ?? true,
        notification_popups: profile.private?.notification_popups ?? true,
        default_language: profile.private?.default_language ?? "",
        story_languages: profile.private?.story_languages ?? [],
    };
}

type DateOfBirth = {
    year: number;
    month: number;
    day: number;
};

function parseDOB(value: string): DateOfBirth | null {
    const parts = value.split("-");
    if (parts.length !== 3) {
        return null;
    }

    const [year, month, day] = parts.map(Number);
    if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) {
        return null;
    }

    return { year, month, day };
}

function ageOn(born: DateOfBirth, now: Date): number {
    const month = now.getUTCMonth() + 1;
    const beforeBirthday = month < born.month || (month === born.month && now.getUTCDate() < born.day);

    return now.getUTCFullYear() - born.year - (beforeBirthday ? 1 : 0);
}

export function formatDOBWithAge(value: string, now: Date): string {
    const born = parseDOB(value);
    if (born === null) {
        return value;
    }

    const parsed = new Date(Date.UTC(born.year, born.month - 1, born.day));
    if (Number.isNaN(parsed.getTime())) {
        return value;
    }

    const age = ageOn(born, now);
    const formatted = parsed.toLocaleDateString(undefined, {
        year: "numeric",
        month: "long",
        day: "2-digit",
        timeZone: "UTC",
    });

    if (age < 0) {
        return formatted;
    }

    return `${formatted} (${age} ${age === 1 ? "year old" : "years old"})`;
}

export function isUnderEighteen(value: string, now: Date): boolean {
    const born = parseDOB(value);

    return born !== null && ageOn(born, now) < ADULT_AGE;
}

export function canWriteLetter(profile: Pick<UserProfile, "dms_from">): boolean {
    return profile.dms_from !== "nobody";
}
