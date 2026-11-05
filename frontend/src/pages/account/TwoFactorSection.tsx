import { toDataURL } from "qrcode";
import { type SubmitEvent, useEffect, useId, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Modal } from "../../components/Modal/Modal";
import { recoveryCodesText, TWO_FACTOR_CODE_LENGTH } from "../../domain/twoFactor";
import { useBeginTwoFactor, useConfirmTwoFactor, useDisableTwoFactor } from "../../hooks/mutations/twoFactor";
import { useTwoFactorStatus } from "../../hooks/queries/twoFactor";
import { useCopyText } from "../../hooks/useCopyText";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import type { TwoFactorEnrolmentResponse } from "../../types/api";
import { errorCode, errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

type EnrolmentQrProps = {
    uri: string;
};

type QrDrawing = {
    url: string | null;
    failure: string | null;
};

type ConfirmEnrolmentProps = {
    enrolment: TwoFactorEnrolmentResponse;
    onClose: () => void;
    onEnabled: (recoveryCodes: string[]) => void;
};

type TurnOnTwoFactorProps = {
    onEnabled: (recoveryCodes: string[]) => void;
};

type RecoveryCodesDialogProps = {
    recoveryCodes: string[];
    onDone: () => void;
};

type DialogFooterProps = {
    formId: string;
    submitLabel: string;
    busy: boolean;
    destructive?: boolean;
    onCancel: () => void;
};

const TITLE = "Two-factor authentication";

const PASSWORD_MISSING = "Enter your current password.";

const CODE_MISSING = `Enter the ${TWO_FACTOR_CODE_LENGTH}-digit code from your authenticator app.`;

const CODE_HINT = `The ${TWO_FACTOR_CODE_LENGTH}-digit code your authenticator app shows now.`;

const TURN_OFF_CODE_MISSING = "Enter the code from your authenticator app, or one of your recovery codes.";

const TURN_OFF_CODE_HINT = `The ${TWO_FACTOR_CODE_LENGTH}-digit code your authenticator app shows now, or one of your recovery codes.`;

const RECOVERY_WARNING =
    "This is the only time these codes are shown. Save them somewhere safe, such as a password manager, before you close this.";

const RECOVERY_USE =
    "If you lose your authenticator app, log in with one of these codes instead. Each code works once. Turning two-factor authentication off and on again gives you new codes.";

const ON_DESCRIPTION = "On. When you log in, you also enter a code from your authenticator app.";

const OFF_DESCRIPTION =
    "Off. Turn it on to ask for a code from an authenticator app as well as your password when you log in.";

const ENROLMENT_STEPS =
    "Scan the QR code with your authenticator app, or type the key into it by hand. Then enter the code it shows. Turning it on logs you out on every other device.";

const QR_SIZE = 200;

const QR_MARGIN = 1;

function DialogFooter({ formId, submitLabel, busy, destructive = false, onCancel }: DialogFooterProps) {
    return (
        <>
            <Button onClick={onCancel}>Cancel</Button>
            <Button type="submit" form={formId} variant={destructive ? "danger" : "primary"} disabled={busy}>
                {submitLabel}
            </Button>
        </>
    );
}

function EnrolmentQr({ uri }: EnrolmentQrProps) {
    const [drawing, setDrawing] = useState<QrDrawing>({ url: null, failure: null });

    useEffect(() => {
        let active = true;

        toDataURL(uri, { width: QR_SIZE, margin: QR_MARGIN })
            .then(url => {
                if (active) {
                    setDrawing({ url, failure: null });
                }
            })
            .catch((failure: unknown) => {
                if (active) {
                    setDrawing({ url: null, failure: errorMessage(failure, "the QR code library failed") });
                }
            });

        return () => {
            active = false;
        };
    }, [uri]);

    if (drawing.failure !== null) {
        return (
            <Banner tone="danger">
                The QR code could not be drawn ({drawing.failure}). Type the key below into your authenticator app
                instead.
            </Banner>
        );
    }

    if (drawing.url === null) {
        return <p>Drawing the QR code…</p>;
    }

    return (
        <img
            className={styles.qr}
            src={drawing.url}
            alt="QR code that adds this account to an authenticator app"
            width={QR_SIZE}
            height={QR_SIZE}
        />
    );
}

function RecoveryCodesDialog({ recoveryCodes, onDone }: RecoveryCodesDialogProps) {
    const copy = useCopyText();
    const { site_name } = useSiteInfo();

    return (
        <Modal
            isOpen
            onClose={onDone}
            closeOnOverlayClick={false}
            title="Save your recovery codes"
            footer={
                <>
                    <Button onClick={() => copy.copy(recoveryCodesText(site_name, recoveryCodes))}>Copy codes</Button>
                    <Button variant="primary" onClick={onDone}>
                        I have saved my codes
                    </Button>
                </>
            }
        >
            <div className={styles.dialog}>
                <Banner tone="warning">{RECOVERY_WARNING}</Banner>
                <p>{RECOVERY_USE}</p>
                <ol className={styles.codes} aria-label="Recovery codes">
                    {recoveryCodes.map(recoveryCode => (
                        <li key={recoveryCode}>
                            <code>{recoveryCode}</code>
                        </li>
                    ))}
                </ol>
                <p>Every other device you were logged in on has been logged out.</p>
                {copy.copied && <Banner tone="success">Codes copied.</Banner>}
                {copy.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {copy.error.message}
                    </Banner>
                )}
            </div>
        </Modal>
    );
}

function ConfirmEnrolment({ enrolment, onClose, onEnabled }: ConfirmEnrolmentProps) {
    const formId = useId();
    const [code, setCode] = useState("");
    const [problem, setProblem] = useState<string | null>(null);
    const confirm = useConfirmTwoFactor(onEnabled);
    const { site_name } = useSiteInfo();

    const failure =
        confirm.error === null
            ? null
            : errorMessage(confirm.error, "Two-factor authentication could not be turned on.");
    const codeError = problem ?? (errorCode(confirm.error) === "invalid_code" ? failure : null);
    const summary = problem ?? failure;

    function cancel() {
        confirm.reset();
        onClose();
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const entered = code.trim();

        if (entered === "") {
            confirm.reset();
            setProblem(CODE_MISSING);
            return;
        }

        setProblem(null);
        confirm.mutate({ code: entered }, { onSuccess: onClose });
    }

    return (
        <Modal
            isOpen
            onClose={cancel}
            closeOnOverlayClick={false}
            title={`Add ${site_name} to your authenticator app`}
            footer={<DialogFooter formId={formId} submitLabel="Turn on" busy={confirm.isPending} onCancel={cancel} />}
        >
            <form id={formId} className={styles.dialog} onSubmit={handleSubmit} noValidate>
                {summary !== null && (
                    <Banner tone="danger" takeFocus>
                        {summary}
                    </Banner>
                )}
                <p>{ENROLMENT_STEPS}</p>
                <EnrolmentQr uri={enrolment.otpauth_uri} />
                <p>
                    Key: <code className={styles.key}>{enrolment.secret}</code>
                </p>
                <TextField
                    label="Code"
                    hint={CODE_HINT}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    maxLength={TWO_FACTOR_CODE_LENGTH}
                    error={codeError}
                    value={code}
                    onChange={event => setCode(event.target.value)}
                />
            </form>
        </Modal>
    );
}

function TurnOnTwoFactor({ onEnabled }: TurnOnTwoFactorProps) {
    const formId = useId();
    const [open, setOpen] = useState(false);
    const [password, setPassword] = useState("");
    const [problem, setProblem] = useState<string | null>(null);
    const [enrolment, setEnrolment] = useState<TwoFactorEnrolmentResponse | null>(null);
    const begin = useBeginTwoFactor();

    const failure =
        begin.error === null ? null : errorMessage(begin.error, "Two-factor authentication could not be set up.");
    const passwordError = problem ?? (errorCode(begin.error) === "incorrect_password" ? failure : null);
    const summary = problem ?? failure;

    function close() {
        setOpen(false);
        setPassword("");
        setProblem(null);
        begin.reset();
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        if (password === "") {
            begin.reset();
            setProblem(PASSWORD_MISSING);
            return;
        }

        setProblem(null);
        begin.mutate(
            { current_password: password },
            {
                onSuccess: started => {
                    close();
                    setEnrolment(started);
                },
            },
        );
    }

    return (
        <>
            <Button
                onClick={() => {
                    begin.reset();
                    setProblem(null);
                    setOpen(true);
                }}
            >
                Turn on
            </Button>
            <Modal
                isOpen={open}
                onClose={close}
                title="Turn on two-factor authentication"
                footer={<DialogFooter formId={formId} submitLabel="Continue" busy={begin.isPending} onCancel={close} />}
            >
                <form id={formId} className={styles.dialog} onSubmit={handleSubmit} noValidate>
                    {summary !== null && (
                        <Banner tone="danger" takeFocus>
                            {summary}
                        </Banner>
                    )}
                    <TextField
                        label="Current password"
                        hint="Enter your password to set up two-factor authentication."
                        type="password"
                        autoComplete="current-password"
                        error={passwordError}
                        value={password}
                        onChange={event => setPassword(event.target.value)}
                    />
                </form>
            </Modal>
            {enrolment !== null && (
                <ConfirmEnrolment enrolment={enrolment} onClose={() => setEnrolment(null)} onEnabled={onEnabled} />
            )}
        </>
    );
}

function TurnOffTwoFactor() {
    const formId = useId();
    const [open, setOpen] = useState(false);
    const [code, setCode] = useState("");
    const [problem, setProblem] = useState<string | null>(null);
    const disable = useDisableTwoFactor();

    const failure =
        disable.error === null
            ? null
            : errorMessage(disable.error, "Two-factor authentication could not be turned off.");
    const codeError = problem ?? (errorCode(disable.error) === "invalid_code" ? failure : null);
    const summary = problem ?? failure;

    function close() {
        setOpen(false);
        setCode("");
        setProblem(null);
        disable.reset();
    }

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const entered = code.trim();

        if (entered === "") {
            disable.reset();
            setProblem(TURN_OFF_CODE_MISSING);
            return;
        }

        setProblem(null);
        disable.mutate({ code: entered }, { onSuccess: close });
    }

    return (
        <>
            <Button
                onClick={() => {
                    disable.reset();
                    setProblem(null);
                    setOpen(true);
                }}
            >
                Turn off
            </Button>
            <Modal
                isOpen={open}
                onClose={close}
                title="Turn off two-factor authentication"
                footer={
                    <DialogFooter
                        formId={formId}
                        submitLabel="Turn off"
                        busy={disable.isPending}
                        destructive
                        onCancel={close}
                    />
                }
            >
                <form id={formId} className={styles.dialog} onSubmit={handleSubmit} noValidate>
                    {summary !== null && (
                        <Banner tone="danger" takeFocus>
                            {summary}
                        </Banner>
                    )}
                    <TextField
                        label="Code"
                        hint={TURN_OFF_CODE_HINT}
                        autoComplete="one-time-code"
                        error={codeError}
                        value={code}
                        onChange={event => setCode(event.target.value)}
                    />
                </form>
            </Modal>
        </>
    );
}

export function TwoFactorSection() {
    const status = useTwoFactorStatus();
    const [recoveryCodes, setRecoveryCodes] = useState<string[] | null>(null);

    function body() {
        if (status.error !== null) {
            return (
                <>
                    <Banner tone="danger">
                        {errorMessage(status.error, "The two-factor setting could not be read.")}
                    </Banner>
                    <Button
                        onClick={() => {
                            status.refetch().catch(() => undefined);
                        }}
                    >
                        Try again
                    </Button>
                </>
            );
        }

        if (status.status === null) {
            return <p role="status">Checking whether two-factor authentication is on…</p>;
        }

        if (status.status.enabled) {
            return (
                <>
                    <p>{ON_DESCRIPTION}</p>
                    <div className={styles.actions}>
                        <TurnOffTwoFactor />
                    </div>
                </>
            );
        }

        return (
            <>
                <p>{OFF_DESCRIPTION}</p>
                <div className={styles.actions}>
                    <TurnOnTwoFactor onEnabled={setRecoveryCodes} />
                </div>
            </>
        );
    }

    return (
        <PaperSheet labelledBy="two-factor-title">
            <h2 id="two-factor-title" className={styles.sheetTitle}>
                {TITLE}
            </h2>
            {body()}
            {recoveryCodes !== null && (
                <RecoveryCodesDialog recoveryCodes={recoveryCodes} onDone={() => setRecoveryCodes(null)} />
            )}
        </PaperSheet>
    );
}
