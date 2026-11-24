import { type SubmitEvent, useId, useRef, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { SelectField, TextAreaField, TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { pictureTooLarge } from "../../domain/attachments";
import {
    bytesToMB,
    changedSettings,
    isSettingShown,
    mbToBytes,
    RATE_LIMIT_OFF,
    SECRET_MASK,
    SETTING_SECTIONS,
    type SettingField,
} from "../../domain/adminSettings";
import { useSendTestEmail, useUpdateAdminSettings, useUploadOGDefaultImage } from "../../hooks/mutations/admin";
import { useAdminSettings } from "../../hooks/queries/admin";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type SettingsFormProps = {
    saved: Readonly<Record<string, string>>;
    onSaved: () => void;
};

type FieldProps = {
    field: SettingField;
    value: string;
    onChange: (value: string) => void;
};

const BUILT_IN_OG_IMAGE = "/Featherine.jpg";

function OGImageInput({ field, value, onChange }: FieldProps) {
    const upload = useUploadOGDefaultImage();
    const maxImageSize = useSiteInfo().max_image_size;
    const [refusal, setRefusal] = useState<string | null>(null);
    const input = useRef<HTMLInputElement>(null);
    const inputId = useId();

    return (
        <div className={styles.ogImage}>
            <img src={value === "" ? BUILT_IN_OG_IMAGE : value} alt={field.label} className={styles.ogImagePreview} />
            <p className={styles.muted}>{field.hint}</p>
            <div className={styles.actions}>
                <Button
                    aria-controls={inputId}
                    disabled={upload.isPending}
                    onClick={() => {
                        input.current?.click();
                    }}
                >
                    {upload.isPending ? "Uploading…" : "Upload image"}
                </Button>
                {value !== "" && <Button onClick={() => onChange("")}>Use the built-in image</Button>}
                <input
                    ref={input}
                    id={inputId}
                    type="file"
                    accept="image/jpeg,.jpg"
                    hidden
                    aria-label={field.label}
                    onChange={event => {
                        const file = event.target.files?.[0];
                        event.target.value = "";
                        if (file === undefined) {
                            return;
                        }

                        const problem = pictureTooLarge(file, maxImageSize);
                        setRefusal(problem);
                        if (problem === null) {
                            upload.mutate(file, { onSuccess: uploaded => onChange(uploaded.image_url) });
                        }
                    }}
                />
            </div>
            {refusal !== null && <p role="alert">{refusal}</p>}
            {upload.error !== null && (
                <p role="alert">{errorMessage(upload.error, "The image could not be uploaded.")}</p>
            )}
        </div>
    );
}

function RateLimitInput({ field, value, onChange }: FieldProps) {
    const isOn = value !== RATE_LIMIT_OFF;
    const [lastNumber, setLastNumber] = useState(isOn ? value : "");

    return (
        <>
            <TextField
                label={field.label}
                hint={field.hint}
                inputMode="numeric"
                required={isOn}
                disabled={!isOn}
                value={isOn ? value : ""}
                onChange={event => {
                    setLastNumber(event.target.value);
                    onChange(event.target.value);
                }}
            />
            <Choice
                type="checkbox"
                label="On"
                aria-label={`${field.label} is on`}
                checked={isOn}
                onChange={event => onChange(event.target.checked ? lastNumber : RATE_LIMIT_OFF)}
            />
        </>
    );
}

function SettingInput({ field, value, onChange }: FieldProps) {
    switch (field.kind) {
        case "image":
            return <OGImageInput field={field} value={value} onChange={onChange} />;
        case "limit":
            return <RateLimitInput field={field} value={value} onChange={onChange} />;
        case "boolean":
            return (
                <Choice
                    type="checkbox"
                    label={field.label}
                    hint={field.hint}
                    checked={value === "true"}
                    onChange={event => onChange(event.target.checked ? "true" : "false")}
                />
            );
        case "select":
            return (
                <SelectField
                    label={field.label}
                    hint={field.hint}
                    options={field.options}
                    value={value}
                    onChange={event => onChange(event.target.value)}
                />
            );
        case "textarea":
            return (
                <TextAreaField
                    label={field.label}
                    hint={field.hint}
                    value={value}
                    onChange={event => onChange(event.target.value)}
                />
            );
        case "secret":
            return (
                <TextField
                    label={field.label}
                    type="password"
                    autoComplete="off"
                    hint={value === SECRET_MASK ? "A value is saved. Type a new one to replace it." : field.hint}
                    value={value}
                    onChange={event => onChange(event.target.value)}
                />
            );
        case "number":
            return (
                <TextField
                    label={field.label}
                    hint={field.hint}
                    inputMode="numeric"
                    value={value}
                    onChange={event => onChange(event.target.value)}
                />
            );
        case "megabytes":
            return (
                <TextField
                    label={field.label}
                    hint={field.hint}
                    inputMode="numeric"
                    value={bytesToMB(value)}
                    onChange={event => onChange(mbToBytes(event.target.value))}
                />
            );
        default:
            return (
                <TextField
                    label={field.label}
                    hint={field.hint}
                    value={value}
                    onChange={event => onChange(event.target.value)}
                />
            );
    }
}

function SettingsForm({ saved, onSaved }: SettingsFormProps) {
    const [draft, setDraft] = useState<Record<string, string>>({ ...saved });
    const update = useUpdateAdminSettings();
    const testEmail = useSendTestEmail();
    const changed = changedSettings(saved, draft);
    const changedCount = Object.keys(changed).length;

    function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        if (changedCount === 0) {
            return;
        }

        update.mutate(changed, { onSuccess: onSaved });
    }

    return (
        <form className={styles.settingsForm} onSubmit={handleSubmit}>
            <nav aria-label="Settings sections" className={styles.settingsIndex}>
                {SETTING_SECTIONS.map(section => (
                    <a key={section.id} href={`#settings-${section.id}`} className={styles.settingsLink}>
                        {section.title}
                    </a>
                ))}
            </nav>
            <div className={styles.settingsSheets}>
                {update.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(update.error, "The settings could not be saved.")}
                    </Banner>
                )}
                {SETTING_SECTIONS.map(section => (
                    <PaperSheet key={section.id} labelledBy={`settings-${section.id}`}>
                        <header className={styles.settingsHead}>
                            <h3 id={`settings-${section.id}`} className={styles.settingsTitle}>
                                {section.title}
                            </h3>
                            <p className={styles.muted}>{section.description}</p>
                        </header>
                        <div className={styles.settingsFields}>
                            {section.fields
                                .filter(field => isSettingShown(field, draft))
                                .map(field => (
                                    <div
                                        key={field.key}
                                        className={[
                                            styles.settingsCell,
                                            (field.kind === "textarea" || field.kind === "image") &&
                                                styles.settingsWide,
                                            field.kind === "limit" && styles.settingsLimit,
                                        ]
                                            .filter(Boolean)
                                            .join(" ")}
                                    >
                                        <SettingInput
                                            field={field}
                                            value={draft[field.key] ?? ""}
                                            onChange={value =>
                                                setDraft(current => ({ ...current, [field.key]: value }))
                                            }
                                        />
                                    </div>
                                ))}
                        </div>
                        {section.id === "email" && (
                            <div className={styles.actions}>
                                <Button disabled={testEmail.isPending} onClick={() => testEmail.mutate()}>
                                    Send me a test email
                                </Button>
                                {testEmail.isSuccess && <p role="status">Sent. Check your inbox.</p>}
                                {testEmail.error !== null && (
                                    <p role="alert">
                                        {errorMessage(testEmail.error, "The test email could not be sent.")}
                                    </p>
                                )}
                            </div>
                        )}
                    </PaperSheet>
                ))}
            </div>
            <div className={styles.saveBar}>
                <p className={styles.muted} role="status">
                    {changedCount === 0
                        ? "Everything is saved."
                        : `${changedCount === 1 ? "1 change" : `${changedCount} changes`} not saved yet.`}
                </p>
                <Button type="submit" variant="primary" disabled={update.isPending || changedCount === 0}>
                    {changedCount === 0
                        ? "No changes to save"
                        : `Save ${changedCount === 1 ? "1 change" : `${changedCount} changes`}`}
                </Button>
            </div>
        </form>
    );
}

export function AdminSettingsPage() {
    usePageTitle("Back office: Settings");
    const { settings, loading, error } = useAdminSettings();
    const [justSaved, setJustSaved] = useState(false);

    return (
        <section className={styles.section} aria-labelledby="settings-title">
            <h2 id="settings-title">Settings</h2>
            {justSaved && (
                <Banner tone="success" takeFocus>
                    Settings saved.
                </Banner>
            )}
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The settings could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading settings…</p>}
            {settings !== null && (
                <SettingsForm
                    key={JSON.stringify(settings.settings)}
                    saved={settings.settings}
                    onSaved={() => setJustSaved(true)}
                />
            )}
        </section>
    );
}
