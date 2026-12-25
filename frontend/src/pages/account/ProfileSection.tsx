import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice, ChoiceGroup } from "../../components/Choice/Choice";
import { SelectField, TextField } from "../../components/FormField/controls";
import { LanguageSettings } from "../../components/LanguageSettings/LanguageSettings";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import {
    type DerivedGender,
    deriveGender,
    DMS_FROM_LABELS,
    GENDER_OPTIONS,
    type GenderChoice,
    hasCustomPronouns,
    isUnderEighteen,
    MAX_GENDER_LENGTH,
    MAX_PRONOUN_LENGTH,
    PROFILE_TABS,
    PRONOUN_DEFAULTS,
    profileRequest,
    pronounsLine,
    storedGender,
} from "../../domain/profile";
import { useUpdateProfile } from "../../hooks/mutations/profile";
import { useReaderLanguages } from "../../hooks/useReaderLanguages";
import { askNotificationPermission } from "../../platform/desktopNotifications";
import type { DMsFrom, ProfileTab, UpdateProfileRequest, UserProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

const DMS_FROM_ORDER: readonly DMsFrom[] = ["everyone", "following", "nobody"];

export type ProfileSectionProps = {
    profile: UserProfile;
};

export function ProfileSection({ profile }: ProfileSectionProps) {
    const [draft, setDraft] = useState<UpdateProfileRequest>(() => profileRequest(profile));
    const [gender, setGender] = useState<DerivedGender>(() => deriveGender(profile.gender));
    const [customPronouns, setCustomPronouns] = useState(() => hasCustomPronouns(profile));
    const save = useUpdateProfile();
    const { browser } = useReaderLanguages();
    const locked = profile.private?.display_name_locked === true;

    function patch(change: Partial<UpdateProfileRequest>) {
        setDraft(current => ({ ...current, ...change }));
        save.reset();
    }

    function chooseGender(choice: GenderChoice) {
        setGender(current => ({ ...current, choice }));
        if (!customPronouns) {
            patch(PRONOUN_DEFAULTS[choice]);
            return;
        }
        save.reset();
    }

    function toggleCustomPronouns(enabled: boolean) {
        setCustomPronouns(enabled);
        if (!enabled) {
            patch(PRONOUN_DEFAULTS[gender.choice]);
            return;
        }
        save.reset();
    }

    return (
        <PaperSheet labelledBy="profile-title" className={styles.wide}>
            <h2 id="profile-title" className={styles.sheetTitle}>
                Your profile
            </h2>
            <form
                className={styles.profileForm}
                onSubmit={event => {
                    event.preventDefault();
                    save.mutate({ ...draft, gender: storedGender(gender.choice, gender.custom) });
                }}
            >
                <div className={styles.column}>
                    <TextField
                        label="Display name"
                        required
                        maxLength={40}
                        value={draft.display_name}
                        disabled={locked}
                        hint={locked ? "Staff have locked your display name." : "Shown on your stories and comments."}
                        onChange={event => {
                            patch({ display_name: event.target.value });
                        }}
                    />
                    <SelectField
                        label="Gender"
                        options={GENDER_OPTIONS.map(option => ({ value: option, label: option }))}
                        value={gender.choice}
                        onChange={event => {
                            chooseGender(event.target.value as GenderChoice);
                        }}
                    />
                    {gender.choice === "Custom" && (
                        <TextField
                            label="Your gender"
                            maxLength={MAX_GENDER_LENGTH}
                            value={gender.custom}
                            onChange={event => {
                                setGender(current => ({ ...current, custom: event.target.value }));
                                save.reset();
                            }}
                        />
                    )}
                    <TextField
                        label="Date of birth"
                        type="date"
                        hint="Optional. Under 18s start with Mature and Explicit stories hidden."
                        value={draft.dob}
                        onChange={event => {
                            const dob = event.target.value;

                            patch(isUnderEighteen(dob, new Date()) ? { dob, hide_mature: true } : { dob });
                        }}
                    />
                    <Choice
                        type="checkbox"
                        label="Show my date of birth and age on my profile"
                        checked={draft.dob_public}
                        onChange={event => {
                            patch({ dob_public: event.target.checked });
                        }}
                    />
                    <Choice
                        type="checkbox"
                        label="Custom pronouns"
                        hint={
                            pronounsLine(draft) === ""
                                ? "No pronouns are shown on your profile."
                                : `Your pronouns are ${pronounsLine(draft)}.`
                        }
                        checked={customPronouns}
                        onChange={event => {
                            toggleCustomPronouns(event.target.checked);
                        }}
                    />
                    {customPronouns && (
                        <div className={styles.pair}>
                            <TextField
                                label="Pronoun"
                                hint="For example she, he or they"
                                maxLength={MAX_PRONOUN_LENGTH}
                                value={draft.pronoun_subject}
                                onChange={event => {
                                    patch({ pronoun_subject: event.target.value });
                                }}
                            />
                            <TextField
                                label="Possessive"
                                hint="For example her, his or their"
                                maxLength={MAX_PRONOUN_LENGTH}
                                value={draft.pronoun_possessive}
                                onChange={event => {
                                    patch({ pronoun_possessive: event.target.value });
                                }}
                            />
                        </div>
                    )}
                    <SimpleTextEditor
                        label="About you"
                        hint="A few lines for readers."
                        rows={6}
                        maxLength={5000}
                        value={draft.bio}
                        onChange={bio => {
                            patch({ bio });
                        }}
                    />
                </div>
                <div className={styles.column}>
                    <TextField
                        label="Website"
                        type="url"
                        placeholder="https://"
                        value={draft.website}
                        onChange={event => {
                            patch({ website: event.target.value });
                        }}
                    />
                    <div className={styles.pair}>
                        <TextField
                            label="Bluesky"
                            placeholder="@you.bsky.social"
                            value={draft.social_bluesky}
                            onChange={event => {
                                patch({ social_bluesky: event.target.value });
                            }}
                        />
                        <TextField
                            label="Fediverse"
                            placeholder="@you@mastodon.social"
                            value={draft.social_fediverse}
                            onChange={event => {
                                patch({ social_fediverse: event.target.value });
                            }}
                        />
                        <TextField
                            label="Tumblr"
                            placeholder="your-blog"
                            value={draft.social_tumblr}
                            onChange={event => {
                                patch({ social_tumblr: event.target.value });
                            }}
                        />
                        <TextField
                            label="X"
                            placeholder="@you"
                            value={draft.social_twitter}
                            onChange={event => {
                                patch({ social_twitter: event.target.value });
                            }}
                        />
                        <TextField
                            label="GitHub"
                            placeholder="you"
                            value={draft.social_github}
                            onChange={event => {
                                patch({ social_github: event.target.value });
                            }}
                        />
                        <TextField
                            label="Discord"
                            placeholder="you"
                            value={draft.social_discord}
                            onChange={event => {
                                patch({ social_discord: event.target.value });
                            }}
                        />
                    </div>
                </div>
                <div className={styles.column}>
                    <ChoiceGroup
                        legend="Who may write you letters"
                        hint="This decides who may start a conversation with you. Conversations you already have carry on."
                    >
                        {DMS_FROM_ORDER.map(option => (
                            <Choice
                                key={option}
                                type="radio"
                                name="dms_from"
                                label={DMS_FROM_LABELS[option]}
                                checked={draft.dms_from === option}
                                onChange={() => {
                                    patch({ dms_from: option });
                                }}
                            />
                        ))}
                    </ChoiceGroup>
                    <ChoiceGroup legend="Email">
                        <Choice
                            type="checkbox"
                            label="Show my email address on my profile"
                            checked={draft.email_public}
                            onChange={event => {
                                patch({ email_public: event.target.checked });
                            }}
                        />
                        <Choice
                            type="checkbox"
                            label="Email me when I have new notes"
                            checked={draft.email_notifications}
                            onChange={event => {
                                patch({ email_notifications: event.target.checked });
                            }}
                        />
                    </ChoiceGroup>
                    <ChoiceGroup legend="Pop-ups">
                        <Choice
                            type="checkbox"
                            label="Pop up new notes on this device"
                            hint="While the site is open in another tab, new notes also appear as a pop-up on your computer or phone. Your browser asks once before the first one."
                            checked={draft.notification_popups}
                            onChange={event => {
                                patch({ notification_popups: event.target.checked });

                                if (event.target.checked) {
                                    askNotificationPermission();
                                }
                            }}
                        />
                    </ChoiceGroup>
                    <ChoiceGroup legend="What you see">
                        <Choice
                            type="checkbox"
                            label="Hide Mature and Explicit stories"
                            hint="They stop appearing in lists and search across the site. Your own stories always show."
                            checked={draft.hide_mature}
                            onChange={event => {
                                patch({ hide_mature: event.target.checked });
                            }}
                        />
                        <LanguageSettings
                            value={{
                                defaultLanguage: draft.default_language === "" ? browser : draft.default_language,
                                storyLanguages: draft.story_languages,
                            }}
                            onChange={next => {
                                patch({ default_language: next.defaultLanguage, story_languages: next.storyLanguages });
                            }}
                        />
                    </ChoiceGroup>
                    <ChoiceGroup legend="Your stories">
                        <Choice
                            type="checkbox"
                            label="Let readers leave kudos"
                            hint="Turned off, your stories show no kudos button and no kudos count. Kudos already left are kept for if you turn it back on."
                            checked={draft.allow_kudos}
                            onChange={event => {
                                patch({ allow_kudos: event.target.checked });
                            }}
                        />
                    </ChoiceGroup>
                    <SelectField
                        label="Open my profile on"
                        hint="The shelf you see first when you open your own profile."
                        options={PROFILE_TABS.map(info => ({ value: info.tab, label: info.label }))}
                        value={draft.default_profile_tab}
                        onChange={event => {
                            patch({ default_profile_tab: event.target.value as ProfileTab });
                        }}
                    />
                </div>
                <div className={styles.formFoot}>
                    {save.error !== null && (
                        <Banner tone="danger" takeFocus>
                            {errorMessage(save.error, "Your profile could not be saved.")}
                        </Banner>
                    )}
                    {save.isSuccess && <Banner tone="success">Saved.</Banner>}
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            variant="primary"
                            disabled={save.isPending || draft.display_name.trim() === ""}
                        >
                            Save your profile
                        </Button>
                    </div>
                </div>
            </form>
        </PaperSheet>
    );
}
