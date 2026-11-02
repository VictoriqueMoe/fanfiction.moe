import { type SubmitEvent, useState } from "react";
import { Navigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import { TurnstileWidget } from "../../components/TurnstileWidget/TurnstileWidget";
import { useRegister } from "../../hooks/mutations/auth";
import { useAuth } from "../../hooks/useAuth";
import { useReturnPath } from "../../hooks/useReturnPath";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { useTurnstile } from "../../hooks/useTurnstile";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AuthPage.module.css";

type RegisterForm = {
    username: string;
    email: string;
    password: string;
    confirmation: string;
    inviteCode: string;
    agreed: boolean;
};

type RegisterProblems = Partial<Record<keyof RegisterForm | "check", string>>;

const EMPTY_FORM: RegisterForm = {
    username: "",
    email: "",
    password: "",
    confirmation: "",
    inviteCode: "",
    agreed: false,
};

const REGISTER_FAILED = "Your account could not be created. Try again.";

function findProblems(form: RegisterForm, needsInvite: boolean, checkPending: boolean): RegisterProblems {
    const problems: RegisterProblems = {};

    if (form.username.trim() === "") {
        problems.username = "Choose a username.";
    }

    if (form.email.trim() === "") {
        problems.email = "Enter your email address.";
    }

    if (form.password === "") {
        problems.password = "Choose a password.";
    }

    if (form.confirmation === "") {
        problems.confirmation = "Enter the password again.";
    }

    if (form.password !== "" && form.confirmation !== "" && form.password !== form.confirmation) {
        problems.confirmation = "The passwords do not match.";
    }

    if (needsInvite && form.inviteCode.trim() === "") {
        problems.inviteCode = "Enter the invite code you were given.";
    }

    if (!form.agreed) {
        problems.agreed = "Agree to the Terms and the Content policy to create an account.";
    }

    if (checkPending) {
        problems.check = "Complete the verification check.";
    }

    return problems;
}

export function RegisterPage() {
    const { registration_type } = useSiteInfo();
    const { user } = useAuth();
    const returnPath = useReturnPath();
    const register = useRegister();
    const turnstile = useTurnstile();
    const [form, setForm] = useState<RegisterForm>(EMPTY_FORM);
    const [problems, setProblems] = useState<RegisterProblems>({});

    const needsInvite = registration_type === "invite";

    if (user !== null) {
        return <Navigate to={returnPath} replace />;
    }

    if (registration_type === "closed") {
        return (
            <div className={styles.page}>
                <header className={styles.header}>
                    <h1>Create an account</h1>
                </header>
                <Banner tone="info">New accounts are closed for now. Check back later.</Banner>
                <div className={styles.links}>
                    <TextLink to="/login">I already have an account</TextLink>
                </div>
            </div>
        );
    }

    function update<K extends keyof RegisterForm>(field: K, value: RegisterForm[K]) {
        setForm(current => ({ ...current, [field]: value }));
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const found = findProblems(form, needsInvite, turnstile.enabled && turnstile.token === "");
        setProblems(found);

        if (Object.keys(found).length > 0) {
            register.reset();
            return;
        }

        register.mutate(
            {
                username: form.username.trim(),
                email: form.email.trim(),
                password: form.password,
                display_name: "",
                remember: false,
                invite_code: needsInvite ? form.inviteCode.trim() : undefined,
                turnstile_token: turnstile.enabled ? turnstile.token : undefined,
            },
            { onSettled: turnstile.reset },
        );
    }

    const summary =
        problems.agreed ??
        problems.check ??
        (register.error === null ? null : errorMessage(register.error, REGISTER_FAILED));

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Create an account</h1>
                <p className={styles.lede}>
                    An account lets you post stories, leave kudos, keep bookmarks and read members-only stories.
                </p>
            </header>
            {summary !== null && (
                <Banner tone="danger" takeFocus>
                    {summary}
                </Banner>
            )}
            <form className={styles.form} onSubmit={handleSubmit} noValidate>
                <TextField
                    label="Username"
                    hint="Letters, numbers and underscores. This is how other readers will see you."
                    name="username"
                    autoComplete="username"
                    value={form.username}
                    onChange={event => update("username", event.target.value)}
                    error={problems.username}
                />
                <TextField
                    label="Email"
                    type="email"
                    hint="Used to reset your password and send the notifications you ask for."
                    name="email"
                    autoComplete="email"
                    value={form.email}
                    onChange={event => update("email", event.target.value)}
                    error={problems.email}
                />
                <TextField
                    label="Password"
                    type="password"
                    hint="Long and unique: a few unrelated words make a strong password."
                    name="password"
                    autoComplete="new-password"
                    value={form.password}
                    onChange={event => update("password", event.target.value)}
                    error={problems.password}
                />
                <TextField
                    label="Confirm password"
                    type="password"
                    name="confirmation"
                    autoComplete="new-password"
                    value={form.confirmation}
                    onChange={event => update("confirmation", event.target.value)}
                    error={problems.confirmation}
                />
                {needsInvite && (
                    <TextField
                        label="Invite code"
                        hint="New accounts need an invite from a member for now."
                        name="invite_code"
                        autoComplete="off"
                        value={form.inviteCode}
                        onChange={event => update("inviteCode", event.target.value)}
                        error={problems.inviteCode}
                    />
                )}
                <Choice
                    type="checkbox"
                    label="I have read the Terms and the Content policy and agree to them."
                    checked={form.agreed}
                    onChange={event => update("agreed", event.target.checked)}
                />
                <TurnstileWidget control={turnstile} />
                <Button
                    type="submit"
                    variant="primary"
                    size="large"
                    className={styles.submit}
                    disabled={register.isPending}
                >
                    Create account
                </Button>
            </form>
            <div className={styles.links}>
                <TextLink to="/login">I already have an account</TextLink>
            </div>
        </div>
    );
}
