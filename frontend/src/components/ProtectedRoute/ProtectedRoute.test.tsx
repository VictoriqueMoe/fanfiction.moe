import { screen } from "@testing-library/react";
import { Route, Routes, useLocation } from "react-router";
import { describe, expect, it } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { type ProviderOptions, renderWithProviders } from "../../test-utils/render";
import { ProtectedRoute } from "./ProtectedRoute";

function LoginProbe() {
    const location = useLocation();
    const from = (location.state as { from?: string } | null)?.from ?? "nowhere";

    return <p>{`login page, back to ${from}`}</p>;
}

function renderGuarded(options: ProviderOptions, permission?: "manage_settings") {
    return renderWithProviders(
        <Routes>
            <Route element={<ProtectedRoute permission={permission} />}>
                <Route path="/account" element={<p>account page</p>} />
            </Route>
            <Route path="/login" element={<LoginProbe />} />
            <Route path="/" element={<p>home page</p>} />
        </Routes>,
        { route: "/account", ...options },
    );
}

describe("ProtectedRoute", () => {
    it("shows the page to a logged-in member", () => {
        // when
        renderGuarded({ user: makeSessionUser() });

        // then
        expect(screen.getByText("account page")).toBeInTheDocument();
    });

    it("sends a visitor to log in and remembers where they were going", () => {
        // when
        renderGuarded({ user: null });

        // then
        expect(screen.getByText("login page, back to /account")).toBeInTheDocument();
    });

    it("offers a retry when the login check failed, rather than treating the member as logged out", () => {
        // when
        renderGuarded({ user: null, auth: { error: new Error("failed to load session") } });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "We could not check your login" })).toBeInTheDocument();
        expect(screen.getByText("failed to load session")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Try again" })).toBeInTheDocument();
    });

    it("sends a member without the permission the page needs to the home page", () => {
        // when
        renderGuarded({ user: makeSessionUser(), auth: { permissions: [] } }, "manage_settings");

        // then
        expect(screen.getByText("home page")).toBeInTheDocument();
        expect(screen.queryByText("account page")).not.toBeInTheDocument();
    });

    it("waits while the login check is still running", () => {
        // when
        renderGuarded({ user: null, auth: { loading: true } });

        // then
        expect(screen.getByRole("status")).toHaveTextContent("Checking your login");
    });
});
