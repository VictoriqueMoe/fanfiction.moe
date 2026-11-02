import { type SubmitEvent, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import { TurnstileWidget } from "../../components/TurnstileWidget/TurnstileWidget";
import { useForgotPassword } from "../../hooks/mutations/auth";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { useTurnstile } from "../../hooks/useTurnstile";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AuthPage.module.css";

const SEND_FAILED = "The reset link could not be sent. Try again.";

export function ForgotPasswordPage() {
    const { email_enabled } = useSiteInfo();
    const forgot = useForgotPassword();
    const turnstile = useTurnstile();
    const [username, setUsername] = useState("");
    const [problem, setProblem] = useState<string | null>(null);

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        if (username.trim() === "") {
            forgot.reset();
            setProblem("Enter your username.");
            return;
        }

        if (turnstile.enabled && turnstile.token === "") {
            forgot.reset();
            setProblem("Complete the verification check.");
            return;
        }

        setProblem(null);
        forgot.mutate(
            { username: username.trim(), turnstile_token: turnstile.enabled ? turnstile.token : undefined },
            { onSettled: turnstile.reset },
        );
    }

    const failure = forgot.error === null ? null : errorMessage(forgot.error, SEND_FAILED);

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Reset your password</h1>
                <p className={styles.lede}>
                    Enter your username and we will email a reset link to the address on your account.
                </p>
            </header>
            {!email_enabled && (
                <Banner tone="warning">
                    This site cannot send email yet, so password resets are not available. Ask the site admin for help.
                </Banner>
            )}
            {forgot.isSuccess ? (
                <Banner tone="success" takeFocus>
                    If that account has an email address, a reset link is on its way. It works for one hour.
                </Banner>
            ) : (
                <>
                    {failure !== null && (
                        <Banner tone="danger" takeFocus>
                            {failure}
                        </Banner>
                    )}
                    <form className={styles.form} onSubmit={handleSubmit} noValidate>
                        <TextField
                            label="Username"
                            name="username"
                            autoComplete="username"
                            value={username}
                            onChange={event => setUsername(event.target.value)}
                            error={problem}
                        />
                        <TurnstileWidget control={turnstile} />
                        <Button
                            type="submit"
                            variant="primary"
                            size="large"
                            className={styles.submit}
                            disabled={forgot.isPending || !email_enabled}
                        >
                            Send reset link
                        </Button>
                    </form>
                </>
            )}
            <div className={styles.links}>
                <TextLink to="/login">Back to log in</TextLink>
            </div>
        </div>
    );
}
