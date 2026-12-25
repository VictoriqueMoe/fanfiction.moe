import { describe, expect, it } from "vitest";
import type { UserProfile } from "../types/api";
import {
    deriveGender,
    formatDOBWithAge,
    hasCustomPronouns,
    identityLine,
    isProfileTab,
    isUnderEighteen,
    isWebAddress,
    memberSince,
    profileHref,
    profileLinks,
    profileRequest,
    pronounsLine,
    storedGender,
} from "./profile";

function profile(edit: Partial<UserProfile>): UserProfile {
    return {
        id: "u1",
        username: "marginalia",
        display_name: "Marginalia",
        bio: "",
        banner_url: "",
        banner_position: 50,
        gender: "",
        pronoun_subject: "",
        pronoun_possessive: "",
        social_twitter: "",
        social_discord: "",
        social_tumblr: "",
        social_github: "",
        social_bluesky: "",
        social_fediverse: "",
        website: "",
        dms_from: "everyone",
        email_public: false,
        stats: { story_count: 0, series_count: 0, bookmark_count: 0, universe_count: 0, follower_count: 0 },
        ...edit,
    };
}

describe("profileHref", () => {
    it.each([
        { name: "the profile itself", tab: undefined, want: "/users/marginalia" },
        { name: "the stories tab", tab: "stories" as const, want: "/users/marginalia/stories" },
        { name: "another tab", tab: "bookmarks" as const, want: "/users/marginalia/bookmarks" },
    ])("$name", ({ tab, want }) => {
        // when
        const got = profileHref("marginalia", tab);

        // then
        expect(got).toBe(want);
    });
});

describe("isProfileTab", () => {
    it.each([
        { value: "series", want: true },
        { value: "theories", want: false },
        { value: undefined, want: false },
    ])("$value is a tab: $want", ({ value, want }) => {
        // when
        const got = isProfileTab(value);

        // then
        expect(got).toBe(want);
    });
});

describe("deriveGender", () => {
    it.each([
        { stored: "", want: { choice: "Prefer not to say", custom: "" } },
        { stored: "Female", want: { choice: "Female", custom: "" } },
        { stored: "Male", want: { choice: "Male", custom: "" } },
        { stored: "Non-binary", want: { choice: "Custom", custom: "Non-binary" } },
        { stored: "Custom", want: { choice: "Custom", custom: "Custom" } },
    ])("reads “$stored”", ({ stored, want }) => {
        // when
        const got = deriveGender(stored);

        // then
        expect(got).toEqual(want);
    });
});

describe("storedGender", () => {
    it.each([
        { choice: "Prefer not to say" as const, custom: "ignored", want: "" },
        { choice: "Female" as const, custom: "", want: "Female" },
        { choice: "Custom" as const, custom: "  Agender ", want: "Agender" },
    ])("saves $choice as “$want”", ({ choice, custom, want }) => {
        // when
        const got = storedGender(choice, custom);

        // then
        expect(got).toBe(want);
    });
});

describe("hasCustomPronouns", () => {
    it.each([
        { name: "nothing chosen", edit: {}, want: false },
        {
            name: "female with she/her",
            edit: { gender: "Female", pronoun_subject: "she", pronoun_possessive: "her" },
            want: false,
        },
        {
            name: "female with they/their",
            edit: { gender: "Female", pronoun_subject: "they", pronoun_possessive: "their" },
            want: true,
        },
        { name: "no gender with xe/xyr", edit: { pronoun_subject: "xe", pronoun_possessive: "xyr" }, want: true },
    ])("$name", ({ edit, want }) => {
        // when
        const got = hasCustomPronouns(profile(edit));

        // then
        expect(got).toBe(want);
    });
});

describe("identityLine", () => {
    it("shows the gender and pronouns that are set", () => {
        // when
        const got = identityLine(profile({ gender: "Female", pronoun_subject: "she", pronoun_possessive: "her" }));

        // then
        expect(got).toBe("Female · she/her");
    });

    it("shows nothing for a member who chose neither", () => {
        // when
        const got = identityLine(profile({}));

        // then
        expect(got).toBe("");
    });
});

describe("pronounsLine", () => {
    it("joins the pronouns that are set", () => {
        // when
        const got = pronounsLine({ pronoun_subject: "she ", pronoun_possessive: "her" });

        // then
        expect(got).toBe("she/her");
    });

    it("is empty when none are set", () => {
        // when
        const got = pronounsLine({ pronoun_subject: "", pronoun_possessive: " " });

        // then
        expect(got).toBe("");
    });
});

describe("isWebAddress", () => {
    it.each([
        { raw: "https://example.com/me", want: true },
        { raw: "javascript:alert(1)", want: false },
        { raw: "example.com", want: false },
    ])("$raw is a web address: $want", ({ raw, want }) => {
        // when
        const got = isWebAddress(raw);

        // then
        expect(got).toBe(want);
    });
});

describe("profileLinks", () => {
    it("builds links from handles and drops a script address", () => {
        // given
        const writer = profile({
            website: "javascript:alert(1)",
            social_bluesky: "@lamps.bsky.social",
            social_tumblr: "lantern-light",
            social_discord: "lamps#0001",
        });

        // when
        const got = profileLinks(writer);

        // then
        expect(got).toEqual([
            { label: "Bluesky", text: "@lamps.bsky.social", href: "https://bsky.app/profile/lamps.bsky.social" },
            { label: "Tumblr", text: "lantern-light", href: "https://lantern-light.tumblr.com" },
            { label: "Discord", text: "lamps#0001", href: null },
        ]);
    });

    it.each([
        { raw: "@fox@mastodon.social", text: "@fox@mastodon.social", href: "https://mastodon.social/@fox" },
        { raw: " fox@Fedi.Example ", text: "@fox@Fedi.Example", href: "https://fedi.example/@fox" },
        {
            raw: "https://pleroma.example/users/fox/",
            text: "pleroma.example/users/fox",
            href: "https://pleroma.example/users/fox/",
        },
        { raw: "@fox", text: "fox", href: null },
        { raw: "fox@evil.example/path", text: "fox@evil.example/path", href: null },
        { raw: "javascript:alert(1)", text: "javascript:alert(1)", href: null },
    ])("shows the Fediverse account $raw", ({ raw, text, href }) => {
        // when
        const got = profileLinks(profile({ social_fediverse: raw }));

        // then
        expect(got).toEqual([{ label: "Fediverse", text, href }]);
    });

    it("shows a public email address as a mail link", () => {
        // when
        const got = profileLinks(profile({ email: "m@example.com", email_public: true }));

        // then
        expect(got).toEqual([{ label: "Email", text: "m@example.com", href: "mailto:m@example.com" }]);
    });

    it("keeps a private address off the writer's own profile", () => {
        // when
        const got = profileLinks(profile({ email: "m@example.com", email_public: false }));

        // then
        expect(got).toEqual([]);
    });
});

describe("formatDOBWithAge", () => {
    const now = new Date("2026-08-02T12:00:00Z");

    it.each([
        { name: "works the age out from the date of birth", dob: "1995-07-15", age: /\(31 years old\)$/ },
        { name: "uses the singular year for a one year old", dob: "2025-01-01", age: /\(1 year old\)$/ },
        { name: "counts the birthday itself as the new age", dob: "2000-08-02", age: /\(26 years old\)$/ },
        {
            name: "still counts last year's age the day before the birthday",
            dob: "2000-08-03",
            age: /\(25 years old\)$/,
        },
        {
            name: "still counts last year's age when the birthday month is yet to come",
            dob: "2000-09-01",
            age: /\(25 years old\)$/,
        },
    ])("$name", ({ dob, age }) => {
        // when
        const formatted = formatDOBWithAge(dob, now);

        // then
        expect(formatted).toMatch(age);
    });

    it("leaves the age off a date of birth that has not happened yet", () => {
        // when
        const formatted = formatDOBWithAge("2030-01-01", now);

        // then
        expect(formatted).not.toMatch(/years old/);
        expect(formatted).toContain("2030");
    });

    it.each(["sometime", "1995-July-15"])("hands back %s exactly as it stands", dob => {
        // when
        const formatted = formatDOBWithAge(dob, now);

        // then
        expect(formatted).toBe(dob);
    });
});

describe("isUnderEighteen", () => {
    const now = new Date("2026-08-02T12:00:00Z");

    it.each([
        { name: "the day before turning 18", dob: "2008-08-03", want: true },
        { name: "on their 18th birthday", dob: "2008-08-02", want: false },
        { name: "an adult", dob: "1990-01-01", want: false },
        { name: "no date given", dob: "", want: false },
    ])("$name", ({ dob, want }) => {
        // when
        const got = isUnderEighteen(dob, now);

        // then
        expect(got).toBe(want);
    });
});

describe("profileRequest", () => {
    it("carries the writer's own settings into the save", () => {
        // given
        const own = profile({
            bio: "Lamps.",
            dms_from: "following",
            private: {
                display_name_locked: false,
                email_verified: true,
                email_notifications: false,
                default_profile_tab: "universes",
                theme: "library",
                dms_from: "following",
                hide_mature: true,
                allow_kudos: false,
                notification_popups: false,
                default_language: "de",
                story_languages: ["de", "en"],
                permissions: [],
                settings: {},
            },
        });

        // when
        const got = profileRequest(own);

        // then
        expect(got.hide_mature).toBe(true);
        expect(got.allow_kudos).toBe(false);
        expect(got.notification_popups).toBe(false);
        expect(got.bio).toBe("Lamps.");
        expect(got.dms_from).toBe("following");
        expect(got.email_notifications).toBe(false);
        expect(got.default_profile_tab).toBe("universes");
        expect(got.default_language).toBe("de");
        expect(got.story_languages).toEqual(["de", "en"]);
    });
});

describe("memberSince", () => {
    it("names the month and year", () => {
        // when
        const got = memberSince("2026-03-08T10:00:00Z");

        // then
        expect(got).toBe("March 2026");
    });

    it("is empty for a missing date", () => {
        // when
        const got = memberSince(undefined);

        // then
        expect(got).toBe("");
    });
});
