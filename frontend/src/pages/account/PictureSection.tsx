import { useId, useRef, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { FormField } from "../../components/FormField/FormField";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { pictureTooLarge } from "../../domain/attachments";
import { profileRequest } from "../../domain/profile";
import { useUpdateProfile, useUploadAvatar, useUploadBanner } from "../../hooks/mutations/profile";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import type { UserProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

export type PictureSectionProps = {
    profile: UserProfile;
};

export function PictureSection({ profile }: PictureSectionProps) {
    const avatar = useUploadAvatar();
    const banner = useUploadBanner();
    const save = useUpdateProfile();
    const avatarInput = useRef<HTMLInputElement>(null);
    const bannerInput = useRef<HTMLInputElement>(null);
    const avatarInputId = useId();
    const bannerInputId = useId();
    const [focus, setFocus] = useState(profile.banner_position);
    const [refusal, setRefusal] = useState<string | null>(null);
    const maxImageSize = useSiteInfo().max_image_size;
    const failure = avatar.error ?? banner.error ?? save.error;

    const send = (file: File | undefined, upload: (picture: File) => void) => {
        if (file === undefined) {
            return;
        }

        const problem = pictureTooLarge(file, maxImageSize);
        setRefusal(problem);
        if (problem === null) {
            upload(file);
        }
    };
    const hasAvatar = profile.avatar_url !== undefined && profile.avatar_url !== "";

    return (
        <PaperSheet labelledBy="picture-title">
            <h2 id="picture-title" className={styles.sheetTitle}>
                Picture and banner
            </h2>
            <div className={styles.picture}>
                {hasAvatar ? (
                    <Polaroid src={profile.avatar_url ?? ""} fastener="tape" className={styles.avatar} />
                ) : (
                    <p className={styles.quiet}>No picture yet. Readers see your initial instead.</p>
                )}
                <div className={styles.actions}>
                    <Button
                        aria-controls={avatarInputId}
                        disabled={avatar.isPending}
                        onClick={() => {
                            avatarInput.current?.click();
                        }}
                    >
                        {hasAvatar ? "Change your picture" : "Add a picture"}
                    </Button>
                    <input
                        ref={avatarInput}
                        id={avatarInputId}
                        type="file"
                        accept="image/*"
                        hidden
                        onChange={event => {
                            send(event.target.files?.[0], avatar.mutate);
                            event.target.value = "";
                        }}
                    />
                </div>
            </div>
            {profile.banner_url !== "" && (
                <div className={styles.bannerPreview}>
                    <img src={profile.banner_url} alt="" style={{ objectPosition: `50% ${focus}%` }} />
                </div>
            )}
            {profile.banner_url !== "" && (
                <FormField
                    label="Banner focus"
                    hint="Slide to choose which part of the banner shows across your profile."
                >
                    {control => (
                        <input
                            {...control}
                            type="range"
                            min={0}
                            max={100}
                            step={1}
                            className={styles.range}
                            value={focus}
                            onChange={event => {
                                setFocus(Number(event.target.value));
                                save.reset();
                            }}
                        />
                    )}
                </FormField>
            )}
            <div className={styles.actions}>
                <Button
                    aria-controls={bannerInputId}
                    disabled={banner.isPending}
                    onClick={() => {
                        bannerInput.current?.click();
                    }}
                >
                    {profile.banner_url === "" ? "Add a banner" : "Change your banner"}
                </Button>
                {profile.banner_url !== "" && (
                    <Button
                        variant="primary"
                        disabled={save.isPending || focus === profile.banner_position}
                        onClick={() => {
                            save.mutate({ ...profileRequest(profile), banner_position: focus });
                        }}
                    >
                        Save the focus
                    </Button>
                )}
                <input
                    ref={bannerInput}
                    id={bannerInputId}
                    type="file"
                    accept="image/*"
                    hidden
                    onChange={event => {
                        send(event.target.files?.[0], banner.mutate);
                        event.target.value = "";
                    }}
                />
            </div>
            {(avatar.isSuccess || banner.isSuccess || save.isSuccess) && <p role="status">Saved.</p>}
            {refusal !== null && (
                <Banner tone="danger" takeFocus>
                    {refusal}
                </Banner>
            )}
            {failure !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(failure, "That picture could not be saved.")}
                </Banner>
            )}
        </PaperSheet>
    );
}
