import { type SubmitEvent, useState } from "react";
import { Navigate, useLocation, useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import { TurnstileWidget } from "../../components/TurnstileWidget/TurnstileWidget";
import { isTwoFactorChallenge, TWO_FACTOR_PATH } from "../../domain/twoFactor";
import { useLogin } from "../../hooks/mutations/auth";
import { useAuth } from "../../hooks/useAuth";
import { useReturnPath } from "../../hooks/useReturnPath";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { useTurnstile } from "../../hooks/useTurnstile";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AuthPage.module.css";

type LoginProblems = {
    username?: string;
    password?: string;
    check?: string;
};

const SIGN_IN_FAILED = "Logging in failed. Try again.";

const SIGN_IN_NOT_KEPT =
    "You logged in, but this browser did not keep you logged in. Allow cookies for this site, then try again.";

function findProblems(username: string, password: string, checkPending: boolean): LoginProblems {
    const problems: LoginProblems = {};

    if (username.trim() === "") {
        problems.username = "Enter your username.";
    }

    if (password === "") {
        problems.password = "Enter your password.";
    }

    if (checkPending) {
        problems.check = "Complete the verification check.";
    }

    return problems;
}

export function LoginPage() {
    const { registration_type } = useSiteInfo();
    const { user, error: sessionError } = useAuth();
    const returnPath = useReturnPath();
    const location = useLocation();
    const navigate = useNavigate();
    const login = useLogin();
    const turnstile = useTurnstile();
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const [remember, setRemember] = useState(false);
    const [problems, setProblems] = useState<LoginProblems>({});

    if (user !== null) {
        return <Navigate to={returnPath} replace />;
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const found = findProblems(username, password, turnstile.enabled && turnstile.token === "");
        setProblems(found);

        if (Object.keys(found).length > 0) {
            login.reset();
            return;
        }

        login.mutate(
            {
                username: username.trim(),
                password,
                remember,
                turnstile_token: turnstile.enabled ? turnstile.token : undefined,
            },
            {
                onSuccess: response => {
                    if (isTwoFactorChallenge(response)) {
                        navigate(TWO_FACTOR_PATH, { state: location.state });
                    }
                },
                onSettled: turnstile.reset,
            },
        );
    }

    function summary(): string | null {
        if (problems.check !== undefined) {
            return problems.check;
        }

        if (login.error !== null) {
            return errorMessage(login.error, SIGN_IN_FAILED);
        }

        if (login.isSuccess && !isTwoFactorChallenge(login.data)) {
            return sessionError?.message ?? SIGN_IN_NOT_KEPT;
        }

        return null;
    }

    const message = summary();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Log in</h1>
                <p className={styles.lede}>Pick up where you left off, with your bookmarks and reading history.</p>
            </header>
            {message !== null && (
                <Banner tone="danger" takeFocus>
                    {message}
                </Banner>
            )}
            <form className={styles.form} onSubmit={handleSubmit} noValidate>
                <TextField
                    label="Username"
                    name="username"
                    autoComplete="username"
                    value={username}
                    onChange={event => setUsername(event.target.value)}
                    error={problems.username}
                />
                <TextField
                    label="Password"
                    type="password"
                    name="password"
                    autoComplete="current-password"
                    value={password}
                    onChange={event => setPassword(event.target.value)}
                    error={problems.password}
                />
                <Choice
                    type="checkbox"
                    label="Remember me"
                    hint="Stay logged in on this device. Leave it off on a shared computer."
                    checked={remember}
                    onChange={event => setRemember(event.target.checked)}
                />
                <TurnstileWidget control={turnstile} />
                <Button
                    type="submit"
                    variant="primary"
                    size="large"
                    className={styles.submit}
                    disabled={login.isPending}
                >
                    Log in
                </Button>
            </form>
            <div className={styles.links}>
                <TextLink to="/forgot-password">Forgot your password?</TextLink>
                {registration_type === "closed" ? (
                    <p className={styles.note}>New accounts are closed for now.</p>
                ) : (
                    <TextLink to="/register">Create an account</TextLink>
                )}
            </div>
        </div>
    );
}
