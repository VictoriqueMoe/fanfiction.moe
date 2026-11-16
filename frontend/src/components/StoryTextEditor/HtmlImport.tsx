import { useState } from "react";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { TextAreaField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import { checkHtmlImport, importHtml } from "./storyMarkdown";
import styles from "./StoryTextEditor.module.css";

export type HtmlImportProps = {
    isOpen: boolean;
    onClose: () => void;
    onImport: (markdown: string) => void;
};

export function HtmlImport({ isOpen, onClose, onImport }: HtmlImportProps) {
    const [html, setHtml] = useState("");
    const check = html.trim() === "" ? null : checkHtmlImport(html);

    return (
        <Modal
            isOpen={isOpen}
            title="Import HTML"
            onClose={onClose}
            footer={
                <Button
                    variant="primary"
                    disabled={html.trim() === ""}
                    onClick={() => {
                        onImport(importHtml(html));
                        setHtml("");
                    }}
                >
                    Import
                </Button>
            }
        >
            <TextAreaField
                label="HTML"
                hint="Paste the HTML of your chapter. It is turned into markdown and added where your cursor was."
                rows={10}
                value={html}
                onChange={event => {
                    setHtml(event.target.value);
                }}
            />
            {check !== null && check.unsupported.length > 0 && (
                <Banner tone="warning" title="Some tags are not kept">
                    <p>Their text is kept, but not what they do:</p>
                    <ul className={styles.missing}>
                        {check.unsupported.map(tag => (
                            <li key={tag}>
                                <code>{`<${tag}>`}</code>
                            </li>
                        ))}
                    </ul>
                </Banner>
            )}
            {check !== null && check.outsidePictures > 0 && (
                <Banner tone="warning" title="Pictures from other sites need uploading">
                    {check.outsidePictures === 1
                        ? "1 picture links to another site or is inside the file. It is kept as a picture to upload, listed above the writing box."
                        : `${check.outsidePictures} pictures link to other sites or are inside the file. They are kept as pictures to upload, listed above the writing box.`}
                </Banner>
            )}
        </Modal>
    );
}
