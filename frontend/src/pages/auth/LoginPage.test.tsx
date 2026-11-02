import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { LoginPage } from "./LoginPage";

type LoginOptions = {
    onSuccess?: (response: unknown) => void;
    onSettled?: () => void;
};

const { useLogin } = vi.hoisted(() => ({ useLogin: vi.fn() }));

vi.mock("../../hooks/mutations/auth", () => ({ useLogin }));

function loginMutation(overrides: Record<string, unknown> = {}) {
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

function renderLogin(options: Parameters<typeof renderWithProviders>[1] = {}) {
    return renderWithProviders(
        <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/login/verify" element={<p>second factor page</p>} />
            <Route path="/" element={<p>home page</p>} />
            <Route path="/stories/new" element={<p>post a story page</p>} />
        </Routes>,
        { route: "/login", ...options },
    );
}

beforeEach(() => {
    useLogin.mockReturnValue(loginMutation());
});

describe("LoginPage", () => {
    it("names the missing fields instead of sending an empty form", async () => {
        // given
        const mutation = loginMutation();
        useLogin.mockReturnValue(mutation);
        renderLogin();

        // when
        await userEvent.click(screen.getByRole("button", { name: "Log in" }));

        // then
        expect(screen.getByText("Enter your username.")).toBeInTheDocument();
        expect(screen.getByText("Enter your password.")).toBeInTheDocument();
        expect(mutation.mutate).not.toHaveBeenCalled();
    });

    it("sends the trimmed username, the password and the remember-me choice", async () => {
        // given
        const mutation = loginMutation();
        useLogin.mockReturnValue(mutation);
        renderLogin();

        // when
        await userEvent.type(screen.getByLabelText("Username"), "  victorique ");
        await userEvent.type(screen.getByLabelText("Password"), "graywolf1");
        await userEvent.click(screen.getByLabelText(/Remember me/));
        await userEvent.click(screen.getByRole("button", { name: "Log in" }));

        // then
        expect(mutation.mutate).toHaveBeenCalledWith(
            { username: "victorique", password: "graywolf1", remember: true, turnstile_token: undefined },
            expect.anything(),
        );
    });

    it("goes to the second-factor page when the account asks for one", async () => {
        // given
        const mutation = loginMutation({
            mutate: vi.fn((_body: unknown, options: LoginOptions) => {
                options.onSuccess?.({ two_factor_required: true });
            }),
        });
        useLogin.mockReturnValue(mutation);
        renderLogin();

        // when
        await userEvent.type(screen.getByLabelText("Username"), "victorique");
        await userEvent.type(screen.getByLabelText("Password"), "graywolf1");
        await userEvent.click(screen.getByRole("button", { name: "Log in" }));

        // then
        expect(await screen.findByText("second factor page")).toBeInTheDocument();
    });

    it("shows the server's reason when the login is refused", () => {
        // given
        useLogin.mockReturnValue(loginMutation({ error: new Error("invalid username or password") }));

        // when
        renderLogin();

        // then
        expect(screen.getByRole("alert")).toHaveTextContent("invalid username or password");
    });

    it("sends a member who is already logged in back where they came from", () => {
        // when
        renderLogin({ user: makeSessionUser(), routeState: { from: "/stories/new" } });

        // then
        expect(screen.getByText("post a story page")).toBeInTheDocument();
    });

    it("says new accounts are closed instead of offering a dead link", () => {
        // when
        renderLogin({ siteInfo: { registration_type: "closed" } });

        // then
        expect(screen.getByText("New accounts are closed for now.")).toBeInTheDocument();
        expect(screen.queryByRole("link", { name: "Create an account" })).not.toBeInTheDocument();
    });
});
