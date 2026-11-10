import { useEffect, useRef, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { TextLink } from "../../components/TextLink/TextLink";
import { useVerifyEmail } from "../../hooks/mutations/auth";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { clearLocationToken, readLocationToken } from "../../platform/location";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { AuthDesk } from "./AuthDesk";
import styles from "./AuthPage.module.css";

function worthRetrying(error: Error): boolean {
    const status = errorStatus(error);

    return status === null || status === 429 || status >= 500;
}

export function VerifyEmailPage() {
    usePageTitle("Verify your email address");
    const { user } = useAuth();
    const [token] = useState(readLocationToken);
    const verification = useVerifyEmail();
    const { mutate } = verification;
    const started = useRef(false);

    useEffect(() => {
        clearLocationToken();

        if (started.current || token === "") {
            return;
        }

        started.current = true;
        mutate({ token });
    }, [mutate, token]);

    const next =
        user === null ? (
            <ButtonLink to="/login" variant="primary" size="large" className={styles.submit}>
                Log in
            </ButtonLink>
        ) : (
            <ButtonLink to="/" variant="primary" size="large" className={styles.submit}>
                Go to the home page
            </ButtonLink>
        );

    return (
        <AuthDesk title="Verify your email address">
            {token === "" && (
                <Banner tone="danger" takeFocus>
                    This link is missing its code. Open the link from your email again.
                </Banner>
            )}
            {token !== "" && verification.isPending && <p role="status">Checking your link...</p>}
            {verification.isSuccess && (
                <>
                    <Banner tone="success" takeFocus>
                        Your email address is verified.
                    </Banner>
                    {next}
                </>
            )}
            {verification.error !== null && (
                <>
                    <Banner tone="danger" takeFocus>
                        {errorMessage(verification.error, "Your email address could not be verified.")}
                    </Banner>
                    {worthRetrying(verification.error) && (
                        <Button type="button" onClick={() => mutate({ token })} className={styles.submit}>
                            Try again
                        </Button>
                    )}
                    <p className={styles.note}>
                        {user === null
                            ? "Log in to send yourself a new link."
                            : "Send yourself a new link from the banner at the top of the page."}
                    </p>
                </>
            )}
            <div className={styles.links}>
                <TextLink to="/">Back to the home page</TextLink>
            </div>
        </AuthDesk>
    );
}
