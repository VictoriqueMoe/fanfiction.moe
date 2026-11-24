import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Modal } from "../../components/Modal/Modal";
import { useDeleteCharacter } from "../../hooks/mutations/universes";
import type { CharacterProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./CharacterPage.module.css";

export type DeleteCharacterProps = {
    character: CharacterProfile;
    onDeleted: () => void;
};

export function DeleteCharacter({ character, onDeleted }: DeleteCharacterProps) {
    const [asking, setAsking] = useState(false);
    const remove = useDeleteCharacter();

    const close = () => {
        setAsking(false);
        remove.reset();
    };

    return (
        <>
            <Button
                variant="danger"
                aria-haspopup="dialog"
                onClick={() => {
                    setAsking(true);
                }}
            >
                Delete the character
            </Button>
            <Modal
                isOpen={asking}
                onClose={close}
                title={`Delete ${character.name}?`}
                footer={
                    <>
                        <Button onClick={close}>Keep them</Button>
                        <Button
                            variant="danger"
                            disabled={remove.isPending}
                            onClick={() => {
                                remove.mutate(character.id, { onSuccess: onDeleted });
                            }}
                        >
                            Delete them
                        </Button>
                    </>
                }
            >
                <div className={styles.dialog}>
                    <p>
                        {character.name} is removed for good, with their picture, profile, relationships and comments.
                        Anyone following them stops. This cannot be undone.
                    </p>
                    {remove.error !== null && (
                        <Banner tone="danger">
                            {errorMessage(remove.error, `${character.name} could not be deleted.`)}
                        </Banner>
                    )}
                </div>
            </Modal>
        </>
    );
}
