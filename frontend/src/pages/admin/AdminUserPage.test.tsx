import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { StaffPermission } from "../../domain/permissions";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { AdminUserDetailResponse } from "../../types/api";
import { AdminUserPage } from "./AdminUserPage";

const mutations = vi.hoisted(() => ({
    useBanUser: vi.fn(),
    useUnbanUser: vi.fn(),
    useLockUser: vi.fn(),
    useUnlockUser: vi.fn(),
    useForceLogout: vi.fn(),
    useSetUserRole: vi.fn(),
    useRemoveUserRole: vi.fn(),
    useSetUserEmail: vi.fn(),
    useVerifyUserEmail: vi.fn(),
    useUnverifyUserEmail: vi.fn(),
    useSetUserDisplayName: vi.fn(),
    useSetUserDisplayNameLock: vi.fn(),
    useResetUserPassword: vi.fn(),
    useDeleteUser: vi.fn(),
}));

const queries = vi.hoisted(() => ({ useAdminUser: vi.fn(), useAdminUserAuditLog: vi.fn() }));

vi.mock("../../hooks/mutations/admin", () => mutations);
vi.mock("../../hooks/queries/admin", () => queries);

function mutation(overrides: Record<string, unknown> = {}) {
    return {
        mutate: vi.fn(),
        reset: vi.fn(),
        isPending: false,
        isSuccess: false,
        error: null,
        data: undefined,
        ...overrides,
    };
}

function member(overrides: Partial<AdminUserDetailResponse> = {}): AdminUserDetailResponse {
    return {
        id: "7d9f1a3c-5e7b-4d1f-9a3c-5e7b9d1f3a5c",
        username: "spammer",
        display_name: "Spammer",
        avatar_url: "",
        banned: false,
        locked: false,
        created_at: "2026-10-01T12:00:00Z",
        email: "spam@example.com",
        email_verified: false,
        display_name_locked: false,
        ...overrides,
    };
}

function renderMember(permissions: StaffPermission[]) {
    return renderWithProviders(<AdminUserPage />, {
        route: "/admin/users/7d9f1a3c-5e7b-4d1f-9a3c-5e7b9d1f3a5c",
        path: "/admin/users/:userId",
        user: makeSessionUser(),
        auth: { permissions },
    });
}

beforeEach(() => {
    for (const hook of Object.values(mutations)) {
        hook.mockReturnValue(mutation());
    }
    queries.useAdminUser.mockReturnValue({ user: member(), loading: false, error: null, refetch: vi.fn() });
    queries.useAdminUserAuditLog.mockReturnValue({
        log: { entries: [], total: 0, limit: 50, offset: 0 },
        loading: false,
        error: null,
        refetch: vi.fn(),
    });
});

describe("AdminUserPage", () => {
    it("bans with the reason typed, once the question is answered", async () => {
        // given
        const ban = mutation();
        mutations.useBanUser.mockReturnValue(ban);
        renderMember(["ban_user"]);

        // when
        await userEvent.type(screen.getByLabelText("Reason for a ban"), " link spam ");
        await userEvent.click(screen.getByRole("button", { name: "Ban" }));

        // then
        expect(ban.mutate).not.toHaveBeenCalled();

        // when
        await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Ban" }));

        // then
        expect(ban.mutate).toHaveBeenCalledWith({ id: member().id, reason: "link spam" }, expect.anything());
    });

    it("asks before logging a member out everywhere, and does nothing when the answer is no", async () => {
        // given
        const logout = mutation();
        mutations.useForceLogout.mockReturnValue(logout);
        renderMember(["ban_user"]);

        // when
        await userEvent.click(screen.getByRole("button", { name: "Log out everywhere" }));
        await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Cancel" }));

        // then
        expect(logout.mutate).not.toHaveBeenCalled();
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });

    it("offers to lift a ban rather than ban again", () => {
        // given
        queries.useAdminUser.mockReturnValue({
            user: member({ banned: true, ban_reason: "spam" }),
            loading: false,
            error: null,
            refetch: vi.fn(),
        });

        // when
        renderMember(["ban_user"]);

        // then
        expect(screen.getByText(/Reason: spam/)).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Lift the ban" })).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Ban" })).not.toBeInTheDocument();
    });

    it("shows only the panels the staff member's permissions allow", () => {
        // when
        renderMember(["view_users"]);

        // then
        expect(screen.queryByRole("heading", { name: "Standing" })).not.toBeInTheDocument();
        expect(screen.queryByRole("heading", { name: "Delete account" })).not.toBeInTheDocument();
        expect(screen.queryByRole("heading", { name: "Password" })).not.toBeInTheDocument();
    });

    it("shows a reset password once, with a way to copy it", () => {
        // given
        mutations.useResetUserPassword.mockReturnValue(mutation({ data: { password: "Xy3kPq9rTz2mWn7v" } }));

        // when
        renderMember(["reset_password"]);

        // then
        expect(screen.getByText("Xy3kPq9rTz2mWn7v")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Copy password" })).toBeInTheDocument();
    });

    it("deletes only once the username is typed", async () => {
        // given
        const remove = mutation();
        mutations.useDeleteUser.mockReturnValue(remove);
        renderMember(["delete_any_user"]);
        await userEvent.click(screen.getByRole("button", { name: "Delete account" }));
        const confirm = screen.getByRole("button", { name: "Delete for good" });

        // when
        await userEvent.type(screen.getByLabelText("Type spammer to confirm"), "spammer");
        await userEvent.click(confirm);

        // then
        expect(remove.mutate).toHaveBeenCalledWith(member().id, expect.anything());
    });

    it("shows why the member could not be loaded", () => {
        // given
        queries.useAdminUser.mockReturnValue({
            user: null,
            loading: false,
            error: new Error("user not found"),
            refetch: vi.fn(),
        });

        // when
        renderMember(["view_users"]);

        // then
        expect(screen.getByText("user not found")).toBeInTheDocument();
    });
});
