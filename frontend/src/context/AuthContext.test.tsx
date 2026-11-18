import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { isUserSessionHeld, setUserSessionHeld } from "../api/sessionLost";
import { useAuth } from "../hooks/useAuth";
import { makeSession, makeSessionUser } from "../test-utils/fixtures";
import { renderWithProviders } from "../test-utils/render";
import type { SessionResponse } from "../types/api";
import { AuthProvider } from "./AuthContext";

const { useSession } = vi.hoisted(() => ({ useSession: vi.fn() }));

vi.mock("../hooks/queries/auth", () => ({ useSession }));

function sessionState(session: SessionResponse | null, overrides: { loading?: boolean; error?: Error | null } = {}) {
    return { session, loading: false, error: null, refetch: vi.fn(), ...overrides };
}

function Probe() {
    const { user, permissions, loading, error } = useAuth();

    return (
        <div>
            <p>{`user: ${user?.display_name ?? "nobody"}`}</p>
            <p>{`verified: ${user === null ? "n/a" : String(user.private.email_verified)}`}</p>
            <p>{`permissions: ${permissions.join(", ") || "none"}`}</p>
            <p>{`loading: ${String(loading)}`}</p>
            <p>{`error: ${error?.message ?? "none"}`}</p>
        </div>
    );
}

function renderProvider() {
    return renderWithProviders(
        <AuthProvider>
            <Probe />
        </AuthProvider>,
        { user: makeSessionUser({ display_name: "Outer Harness" }) },
    );
}

beforeEach(() => {
    setUserSessionHeld(false);
});

describe("AuthProvider", () => {
    it("reports nobody signed in, not the harness's user, for a signed-out visitor", () => {
        // given
        useSession.mockReturnValue(sessionState({ authenticated: false }));

        // when
        renderProvider();

        // then
        expect(screen.getByText("user: nobody")).toBeInTheDocument();
        expect(screen.getByText("permissions: none")).toBeInTheDocument();
        expect(isUserSessionHeld()).toBe(false);
    });

    it("joins the member and their own fields, and keeps only the staff permissions it knows", () => {
        // given
        useSession.mockReturnValue(
            sessionState(
                makeSession({
                    user: { id: "1", username: "victorique", display_name: "Victorique" },
                    private: {
                        display_name_locked: false,
                        email_verified: false,
                        email_notifications: true,
                        default_profile_tab: "stories",
                        theme: "",
                        dms_from: "everyone",
                        hide_mature: false,
                        allow_kudos: true,
                        notification_popups: true,
                        default_language: "",
                        story_languages: [],
                        settings: {},
                    },
                    permissions: ["wrangle_categories", "something_new"],
                }),
            ),
        );

        // when
        renderProvider();

        // then the session is held, so a later 401 counts as a lost session
        expect(screen.getByText("user: Victorique")).toBeInTheDocument();
        expect(screen.getByText("verified: false")).toBeInTheDocument();
        expect(screen.getByText("permissions: wrangle_categories")).toBeInTheDocument();
        expect(isUserSessionHeld()).toBe(true);
    });

    it("passes on a failed session check instead of treating it as signed out", () => {
        // given
        useSession.mockReturnValue(sessionState(null, { error: new Error("failed to load session") }));

        // when
        renderProvider();

        // then
        expect(screen.getByText("user: nobody")).toBeInTheDocument();
        expect(screen.getByText("error: failed to load session")).toBeInTheDocument();
    });
});
