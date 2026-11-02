import { type SubmitEvent, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import { TRUSTED_DEVICE_DAYS, TWO_FACTOR_CODE_LENGTH } from "../../domain/twoFactor";
import { useVerifyTwoFactor } from "../../hooks/mutations/twoFactor";
import { useReturnPath } from "../../hooks/useReturnPath";
import { errorCode, errorMessage } from "../../utils/errorMessage";
import styles from "./AuthPage.module.css";

const LOGIN_PATH = "/login";

const CHALLENGE_EXPIRED = "two_factor_expired";

const INVALID_CODE = "invalid_code";

const EXPIRED_MESSAGE = "Logging in took too long, so this attempt has ended. Log in again to get a fresh one.";

const CODE_MISSING = `Enter the ${TWO_FACTOR_CODE_LENGTH}-digit code from your authenticator app.`;

const RECOVERY_CODE_MISSING = "Enter one of the recovery codes you saved when you turned on two-factor authentication.";

const VERIFY_FAILED = "The code could not be checked. Try again.";

export function TwoFactorPage() {
    const returnPath = useReturnPath();
    const location = useLocation();
    const navigate = useNavigate();
    const verify = useVerifyTwoFactor();
    const [code, setCode] = useState("");
    const [recovering, setRecovering] = useState(false);
    const [trustDevice, setTrustDevice] = useState(false);
    const [problem, setProblem] = useState<string | null>(null);

    const failureCode = errorCode(verify.error);
    const failure = verify.error === null ? null : errorMessage(verify.error, VERIFY_FAILED);
    const codeError = problem ?? (failureCode === INVALID_CODE ? failure : null);
    const summary = problem ?? failure;

    if (failureCode === CHALLENGE_EXPIRED) {
        return (
            <div className={styles.page}>
                <header className={styles.header}>
                    <h1>Enter your security code</h1>
                </header>
                <Banner tone="danger" takeFocus>
                    {EXPIRED_MESSAGE}
                </Banner>
                <div className={styles.links}>
                    <TextLink to={LOGIN_PATH} state={location.state}>
                        Log in again
                    </TextLink>
                </div>
            </div>
        );
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const entered = code.trim();

        if (entered === "") {
            verify.reset();
            setProblem(recovering ? RECOVERY_CODE_MISSING : CODE_MISSING);
            return;
        }

        setProblem(null);
        verify.mutate(
            { code: entered, trust_device: trustDevice },
            {
                onSuccess: () => {
                    navigate(returnPath, { replace: true });
                },
            },
        );
    }

    function switchMode() {
        verify.reset();
        setProblem(null);
        setCode("");
        setRecovering(!recovering);
    }

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>{recovering ? "Use a recovery code" : "Enter your security code"}</h1>
                <p className={styles.lede}>
                    {recovering
                        ? "Enter one of the recovery codes you saved when you turned on two-factor authentication. Each code works once."
                        : `Open your authenticator app and type the ${TWO_FACTOR_CODE_LENGTH}-digit code it shows for this site.`}
                </p>
            </header>
            {summary !== null && (
                <Banner tone="danger" takeFocus>
                    {summary}
                </Banner>
            )}
            <form className={styles.form} onSubmit={handleSubmit} noValidate>
                <TextField
                    key={recovering ? "recovery" : "app"}
                    label={recovering ? "Recovery code" : "Security code"}
                    name="code"
                    inputMode={recovering ? "text" : "numeric"}
                    autoComplete={recovering ? "off" : "one-time-code"}
                    maxLength={recovering ? undefined : TWO_FACTOR_CODE_LENGTH}
                    value={code}
                    onChange={event => setCode(event.target.value)}
                    error={codeError}
                    className={recovering ? undefined : styles.code}
                />
                <Choice
                    type="checkbox"
                    label={`Trust this device for ${TRUSTED_DEVICE_DAYS} days`}
                    hint="You will not be asked for a code here again until then."
                    checked={trustDevice}
                    onChange={event => setTrustDevice(event.target.checked)}
                />
                <Button
                    type="submit"
                    variant="primary"
                    size="large"
                    className={styles.submit}
                    disabled={verify.isPending}
                >
                    Verify
                </Button>
            </form>
            <div className={styles.links}>
                <Button type="button" variant="ghost" size="small" onClick={switchMode}>
                    {recovering ? "Use the code from your authenticator app" : "Lost your phone? Use a recovery code"}
                </Button>
                <TextLink to={LOGIN_PATH} state={location.state} tone="muted">
                    Cancel and go back
                </TextLink>
            </div>
        </div>
    );
}
