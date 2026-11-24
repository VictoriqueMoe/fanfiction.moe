import { useId, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { Choice } from "../../components/Choice/Choice";
import { type SelectOption, SelectField, TextField } from "../../components/FormField/controls";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Polaroid } from "../../components/library/Polaroid/Polaroid";
import { RichTextEditor } from "../../components/RichTextEditor/RichTextEditor";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { pictureTooLarge } from "../../domain/attachments";
import { profileHref } from "../../domain/profile";
import { castHref } from "../../domain/works";
import {
    useSetCharacterRelationships,
    useUpdateCharacterProfile,
    useUploadCharacterImage,
} from "../../hooks/mutations/universes";
import { useCharacterProfile } from "../../hooks/queries/universes";
import { useCategory, useCharacters, useMyCharactersWithoutFandom } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import type { CharacterProfile, CharacterRelationshipInput } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./CharacterPage.module.css";
import { DeleteCharacter } from "./DeleteCharacter";

type EditorProps = {
    character: CharacterProfile;
};

function ProfileEditor({ character }: EditorProps) {
    const navigate = useNavigate();
    const { user } = useAuth();
    const ownsIt = user !== null && character.owner?.id === user.id;
    const { category } = useCategory(character.category_id ?? "");
    const [name, setName] = useState(character.name);
    const [description, setDescription] = useState(character.description ?? "");
    const [backstory, setBackstory] = useState(character.backstory);
    const [open, setOpen] = useState(character.is_open);
    const [links, setLinks] = useState<CharacterRelationshipInput[]>(
        character.relationships
            .filter(relationship => relationship.direction === "to")
            .map(relationship => ({ related_id: relationship.id, label: relationship.label })),
    );
    const withoutFandom = character.category_id === null;
    const { characters: fandomCast } = useCharacters(character.category_id === null ? [] : [character.category_id]);
    const { characters: ownCast } = useMyCharactersWithoutFandom(withoutFandom);
    const cast = withoutFandom ? ownCast : fandomCast;
    const update = useUpdateCharacterProfile();
    const relate = useSetCharacterRelationships();
    const upload = useUploadCharacterImage();
    const maxImageSize = useSiteInfo().max_image_size;
    const [refusal, setRefusal] = useState<string | null>(null);
    const fileInput = useRef<HTMLInputElement>(null);
    const fileInputId = useId();
    const options: readonly SelectOption[] = [
        { value: "", label: "Pick a character" },
        ...cast.filter(other => other.id !== character.id).map(other => ({ value: other.id, label: other.name })),
    ];
    const failure = update.error ?? relate.error ?? upload.error;

    return (
        <div className={styles.editor}>
            <PaperSheet labelledBy="profile-editor-title">
                <h2 id="profile-editor-title" className={styles.sheetTitle}>
                    Profile
                </h2>
                <form
                    className={styles.form}
                    onSubmit={event => {
                        event.preventDefault();
                        const complete = links.filter(link => link.related_id !== "" && link.label.trim() !== "");
                        update.mutate(
                            { characterId: character.id, input: { name, description, backstory, is_open: open } },
                            {
                                onSuccess: () => {
                                    relate.mutate(
                                        { characterId: character.id, relationships: complete },
                                        {
                                            onSuccess: () => {
                                                navigate(`/characters/${character.id}`);
                                            },
                                        },
                                    );
                                },
                            },
                        );
                    }}
                >
                    <TextField
                        label="Name"
                        maxLength={100}
                        value={name}
                        onChange={event => {
                            setName(event.target.value);
                        }}
                    />
                    <SimpleTextEditor
                        label="Short description"
                        hint="Shown under their name on cards."
                        rows={2}
                        maxLength={500}
                        value={description}
                        onChange={setDescription}
                    />
                    <RichTextEditor
                        label="Backstory"
                        content={backstory}
                        onChange={setBackstory}
                        placeholder="Where they come from…"
                    />
                    {character.is_original && (
                        <Choice
                            type="checkbox"
                            label="Other writers can put this character in their stories"
                            hint="Turning this off stops new stories by other writers. Stories that already have them keep them."
                            checked={open}
                            onChange={event => {
                                setOpen(event.target.checked);
                            }}
                        />
                    )}
                    <fieldset className={styles.form}>
                        <legend className={styles.sheetTitle}>Relationships</legend>
                        {links.map((link, index) => (
                            <div key={`${index}:${link.related_id}`} className={styles.relationRow}>
                                <TextField
                                    label="Is…"
                                    placeholder="sister of"
                                    maxLength={60}
                                    value={link.label}
                                    onChange={event => {
                                        setLinks(
                                            links.map((other, at) =>
                                                at === index ? { ...other, label: event.target.value } : other,
                                            ),
                                        );
                                    }}
                                />
                                <SelectField
                                    label="…of"
                                    options={options}
                                    value={link.related_id}
                                    onChange={event => {
                                        setLinks(
                                            links.map((other, at) =>
                                                at === index ? { ...other, related_id: event.target.value } : other,
                                            ),
                                        );
                                    }}
                                />
                                <Button
                                    variant="ghost"
                                    onClick={() => {
                                        setLinks(links.filter((_, at) => at !== index));
                                    }}
                                >
                                    Remove
                                </Button>
                            </div>
                        ))}
                        <div className={styles.actions}>
                            <Button
                                size="small"
                                disabled={links.length >= 50}
                                onClick={() => {
                                    setLinks([...links, { related_id: "", label: "" }]);
                                }}
                            >
                                Add a relationship
                            </Button>
                        </div>
                    </fieldset>
                    {failure !== null && (
                        <Banner tone="danger">{errorMessage(failure, "The profile could not be saved.")}</Banner>
                    )}
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            variant="primary"
                            disabled={name.trim() === "" || update.isPending || relate.isPending}
                        >
                            Save the profile
                        </Button>
                        <ButtonLink to={`/characters/${character.id}`} variant="ghost">
                            Cancel
                        </ButtonLink>
                    </div>
                </form>
            </PaperSheet>
            <PaperSheet labelledBy="picture-title">
                <h2 id="picture-title" className={styles.sheetTitle}>
                    Picture
                </h2>
                {character.image_url !== undefined && character.image_url !== "" && (
                    <Polaroid src={character.image_url} fastener="clip" caption={character.name} />
                )}
                {upload.isSuccess && <p role="status">Picture saved.</p>}
                {refusal !== null && <Banner tone="danger">{refusal}</Banner>}
                <div className={styles.actions}>
                    <Button
                        aria-controls={fileInputId}
                        disabled={upload.isPending}
                        onClick={() => {
                            fileInput.current?.click();
                        }}
                    >
                        {character.image_url ? "Change the picture" : "Add a picture"}
                    </Button>
                    <input
                        ref={fileInput}
                        id={fileInputId}
                        type="file"
                        accept="image/*"
                        hidden
                        onChange={event => {
                            const file = event.target.files?.[0];
                            event.target.value = "";
                            if (file === undefined) {
                                return;
                            }

                            const problem = pictureTooLarge(file, maxImageSize);
                            setRefusal(problem);
                            if (problem === null) {
                                upload.mutate({ characterId: character.id, file });
                            }
                        }}
                    />
                </div>
            </PaperSheet>
            {(character.can_delete || ownsIt) && (
                <PaperSheet labelledBy="delete-title">
                    <h2 id="delete-title" className={styles.sheetTitle}>
                        Delete
                    </h2>
                    {character.can_delete ? (
                        <div className={styles.actions}>
                            <DeleteCharacter
                                character={character}
                                onDeleted={() => {
                                    if (category !== null) {
                                        navigate(castHref(category));
                                        return;
                                    }

                                    navigate(
                                        character.owner === undefined ? "/" : profileHref(character.owner.username),
                                    );
                                }}
                            />
                        </div>
                    ) : (
                        <p className={styles.note}>
                            {character.name} can be deleted once no story lists them, your drafts included.
                        </p>
                    )}
                </PaperSheet>
            )}
        </div>
    );
}

export function CharacterEditPage() {
    const { characterId = "" } = useParams();
    const { character, loading, error } = useCharacterProfile(characterId);
    usePageTitle(character === null ? undefined : `Edit ${character.name}`);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (character === null) {
        return loading ? <p role="status">Loading…</p> : null;
    }

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: `/characters/${character.id}`, label: character.name }]}
                title="Edit the profile"
            />
            <ProfileEditor key={character.id} character={character} />
        </div>
    );
}
