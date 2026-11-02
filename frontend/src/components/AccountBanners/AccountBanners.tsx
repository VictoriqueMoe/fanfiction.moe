import { useResendVerification } from "../../hooks/mutations/auth";
import { useAuth } from "../../hooks/useAuth";
import { useSessionLost } from "../../hooks/useSessionLost";
import type { SessionUser } from "../../types/app";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import styles from "./AccountBanners.module.css";

type UserBannerProps = {
    user: SessionUser;
};

function graceDate(graceUntil: string | undefined): string | null {
    if (graceUntil === undefined || graceUntil === "") {
        return null;
    }

    const deadline = new Date(graceUntil);

    if (Number.isNaN(deadline.getTime()) || deadline.getTime() <= Date.now()) {
        return null;
    }

    return deadline.toLocaleDateString(undefined, { day: "numeric", month: "long", year: "numeric" });
}

function SessionLostBanner() {
    const lost = useSessionLost();

    if (!lost) {
        return null;
    }

    return (
        <Banner tone="danger" title="You have been logged out">
            <p>Copy anything you were writing, then reload the page and log in again.</p>
            <Button size="small" className={styles.action} onClick={() => window.location.reload()}>
                Reload now
            </Button>
        </Banner>
    );
}

function LockedBanner({ user }: UserBannerProps) {
    if (user.locked !== true) {
        return null;
    }

    return (
        <Banner tone="warning" title="Your account is locked">
            {user.lock_reason !== undefined && user.lock_reason !== "" && <p>Reason: {user.lock_reason}</p>}
            <p>You can still read, but you cannot post, comment or change your account until staff unlock it.</p>
        </Banner>
    );
}

function VerifyEmailBanner({ user }: UserBannerProps) {
    const resend = useResendVerification();

    if (user.private.email_verified) {
        return null;
    }

    const deadline = graceDate(user.private.verify_grace_until);

    return (
        <Banner tone={deadline === null ? "warning" : "info"} title="Verify your email address">
            <p>
                {deadline === null
                    ? "Open the link we emailed you before you post, comment or change your account."
                    : `Open the link we emailed you. Until ${deadline} everything works as normal; after that you need to verify before you post, comment or change your account.`}
            </p>
            {resend.isSuccess ? (
                <p role="status">A new link is on its way.</p>
            ) : (
                <Button
                    size="small"
                    className={styles.action}
                    disabled={resend.isPending}
                    onClick={() => resend.mutate()}
                >
                    Send a new link
                </Button>
            )}
            {resend.error !== null && (
                <p role="alert">{errorMessage(resend.error, "The link could not be sent. Try again.")}</p>
            )}
        </Banner>
    );
}

export function AccountBanners() {
    const { user } = useAuth();

    return (
        <div className={styles.stack}>
            <SessionLostBanner />
            {user !== null && <LockedBanner user={user} />}
            {user !== null && <VerifyEmailBanner user={user} />}
        </div>
    );
}
