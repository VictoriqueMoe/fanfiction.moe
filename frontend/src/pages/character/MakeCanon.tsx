import { useState } from "react";
import { useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Modal } from "../../components/Modal/Modal";
import { useMakeCharacterCanon } from "../../hooks/mutations/universes";
import type { CharacterProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./CharacterPage.module.css";

export type MakeCanonProps = {
    character: CharacterProfile;
    fandom: string;
};

export function MakeCanon({ character, fandom }: MakeCanonProps) {
    const navigate = useNavigate();
    const [asking, setAsking] = useState(false);
    const makeCanon = useMakeCharacterCanon();

    const close = () => {
        setAsking(false);
        makeCanon.reset();
    };

    return (
        <>
            <Button
                aria-haspopup="dialog"
                onClick={() => {
                    setAsking(true);
                }}
            >
                This is a canon character
            </Button>
            <Modal
                isOpen={asking}
                onClose={close}
                title={`Make ${character.name} a canon character?`}
                footer={
                    <>
                        <Button onClick={close}>Keep as an OC</Button>
                        <Button
                            variant="primary"
                            disabled={makeCanon.isPending}
                            onClick={() => {
                                makeCanon.mutate(character.id, {
                                    onSuccess: canon => {
                                        setAsking(false);
                                        navigate(`/characters/${canon.id}`);
                                    },
                                });
                            }}
                        >
                            Make them canon
                        </Button>
                    </>
                }
            >
                <div className={styles.dialog}>
                    <p>
                        {character.name} joins the cast of {fandom} for every writer and stops being an original
                        character. The backstory is removed. The picture, stories and pairings stay.
                    </p>
                    <p>
                        They are checked like any new character added to a fandom. If {fandom} already lists{" "}
                        {character.name}, this one is joined into that character instead.
                    </p>
                    {makeCanon.error !== null && (
                        <Banner tone="danger">
                            {errorMessage(makeCanon.error, `${character.name} could not be made canon.`)}
                        </Banner>
                    )}
                </div>
            </Modal>
        </>
    );
}
