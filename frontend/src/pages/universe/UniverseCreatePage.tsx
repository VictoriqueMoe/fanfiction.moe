import { useState } from "react";
import { useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CoverPicker } from "../../components/CoverPicker/CoverPicker";
import { TextField } from "../../components/FormField/controls";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { applyCover, type CoverChoice } from "../../domain/posting";
import { useUploadUniverseCover } from "../../hooks/mutations/universes";
import { useCreateUniverse } from "../../hooks/mutations/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./UniverseCreatePage.module.css";

export function UniverseCreatePage() {
    usePageTitle("Start a universe");
    const navigate = useNavigate();
    const [name, setName] = useState("");
    const [overview, setOverview] = useState("");
    const [cover, setCover] = useState<CoverChoice>({ kind: "keep" });
    const [caption, setCaption] = useState("");
    const create = useCreateUniverse();
    const uploadCover = useUploadUniverseCover();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Start a universe</h1>
                <p className={styles.lede}>
                    A universe is a world of your own. Every story set in it is listed with it, and you can file
                    original characters in it.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    create.mutate(
                        { name: name.trim(), overview: overview.trim(), cover_caption: caption },
                        {
                            onSuccess: created => {
                                applyCover(
                                    cover,
                                    file => uploadCover.mutateAsync({ universeId: created.id, file }),
                                    () => Promise.resolve(),
                                )
                                    .then(() => {
                                        navigate(`/universes/${created.id}`);
                                    })
                                    .catch((error: unknown) => {
                                        navigate(`/universes/${created.id}/settings`, {
                                            state: {
                                                coverError: errorMessage(error, "the picture could not be uploaded"),
                                            },
                                        });
                                    });
                            },
                        },
                    );
                }}
            >
                <TextField
                    label="Name (required)"
                    maxLength={100}
                    value={name}
                    onChange={event => {
                        setName(event.target.value);
                    }}
                />
                <SimpleTextEditor
                    label="Overview"
                    hint="What a reader needs to know before they start. Up to 5,000 characters."
                    rows={6}
                    maxLength={5000}
                    value={overview}
                    onChange={setOverview}
                />
                <CoverPicker
                    current={null}
                    value={cover}
                    onChange={setCover}
                    caption={caption}
                    onCaptionChange={setCaption}
                    when="when you create the universe"
                />
                {create.error !== null && (
                    <Banner tone="danger">{errorMessage(create.error, "The universe could not be created.")}</Banner>
                )}
                <div className={styles.actions}>
                    <Button
                        type="submit"
                        variant="primary"
                        size="large"
                        disabled={name.trim() === "" || create.isPending || uploadCover.isPending}
                    >
                        Create universe
                    </Button>
                    <ButtonLink to="/browse" variant="ghost" size="large">
                        Cancel
                    </ButtonLink>
                </div>
            </form>
        </div>
    );
}
