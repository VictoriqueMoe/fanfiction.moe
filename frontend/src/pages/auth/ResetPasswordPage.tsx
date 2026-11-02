import { type SubmitEvent, useEffect, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import { useResetPassword } from "../../hooks/mutations/auth";
import { clearLocationToken, readLocationToken } from "../../platform/location";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AuthPage.module.css";

type ResetProblems = {
    password?: string;
    confirmation?: string;
};

const RESET_FAILED = "Your password could not be reset. Try again.";

function findProblems(password: string, confirmation: string): ResetProblems {
    const problems: ResetProblems = {};

    if (password === "") {
        problems.password = "Enter a new password.";
    }

    if (confirmation === "") {
        problems.confirmation = "Enter the new password again.";
    }

    if (password !== "" && confirmation !== "" && password !== confirmation) {
        problems.confirmation = "The passwords do not match.";
    }

    return problems;
}

export function ResetPasswordPage() {
    const [token] = useState(readLocationToken);
    const reset = useResetPassword();
    const [password, setPassword] = useState("");
    const [confirmation, setConfirmation] = useState("");
    const [problems, setProblems] = useState<ResetProblems>({});

    useEffect(() => {
        clearLocationToken();
    }, []);

    if (token === "") {
        return (
            <div className={styles.page}>
                <header className={styles.header}>
                    <h1>Choose a new password</h1>
                </header>
                <Banner tone="danger" takeFocus>
                    This link is missing its code. Open the link from your email again, or ask for a new one.
                </Banner>
                <div className={styles.links}>
                    <TextLink to="/forgot-password">Send me a new link</TextLink>
                </div>
            </div>
        );
    }

    if (reset.isSuccess) {
        return (
            <div className={styles.page}>
                <header className={styles.header}>
                    <h1>Choose a new password</h1>
                </header>
                <Banner tone="success" takeFocus>
                    Your password is changed. Every device that was logged in has been logged out, so log in again with
                    the new one.
                </Banner>
                <ButtonLink to="/login" variant="primary" size="large" className={styles.submit}>
                    Log in
                </ButtonLink>
            </div>
        );
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const found = findProblems(password, confirmation);
        setProblems(found);

        if (Object.keys(found).length > 0) {
            reset.reset();
            return;
        }

        reset.mutate({ token, new_password: password });
    }

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Choose a new password</h1>
                <p className={styles.lede}>Changing it logs you out everywhere, including any trusted devices.</p>
            </header>
            {reset.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(reset.error, RESET_FAILED)}
                </Banner>
            )}
            <form className={styles.form} onSubmit={handleSubmit} noValidate>
                <TextField
                    label="New password"
                    type="password"
                    name="password"
                    autoComplete="new-password"
                    value={password}
                    onChange={event => setPassword(event.target.value)}
                    error={problems.password}
                />
                <TextField
                    label="Confirm new password"
                    type="password"
                    name="confirmation"
                    autoComplete="new-password"
                    value={confirmation}
                    onChange={event => setConfirmation(event.target.value)}
                    error={problems.confirmation}
                />
                <Button
                    type="submit"
                    variant="primary"
                    size="large"
                    className={styles.submit}
                    disabled={reset.isPending}
                >
                    Change password
                </Button>
            </form>
        </div>
    );
}
