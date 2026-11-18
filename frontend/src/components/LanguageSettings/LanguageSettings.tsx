import { languageName } from "../../domain/works";
import { useLanguages } from "../../hooks/queries/works";
import type { LanguageChoice } from "../../hooks/useReaderLanguages";
import type { Language } from "../../types/api";
import { Button } from "../Button/Button";
import { Combobox } from "../Combobox/Combobox";
import { SelectField } from "../FormField/controls";
import styles from "./LanguageSettings.module.css";

export type LanguageSettingsProps = {
    value: LanguageChoice;
    onChange: (next: LanguageChoice) => void;
};

export function LanguageSettings({ value, onChange }: LanguageSettingsProps) {
    const { languages } = useLanguages();
    const unpicked = languages.filter(language => !value.storyLanguages.includes(language.code));

    return (
        <div className={styles.settings}>
            <SelectField
                label="Default language"
                hint="New stories start in it, and search matches the forms of words in it."
                options={languages.map(language => ({ value: language.code, label: language.name }))}
                value={value.defaultLanguage}
                onChange={event => {
                    onChange({ ...value, defaultLanguage: event.target.value });
                }}
            />
            <div className={styles.chosen}>
                <Combobox<Language>
                    label="Only show stories in"
                    hint={
                        value.storyLanguages.length === 0
                            ? "You see stories in every language. Pick languages to hide the rest everywhere, numbers included. Your own stories always show."
                            : "Stories in other languages are hidden everywhere, numbers included. Your own stories always show."
                    }
                    placeholder="English"
                    search={query => {
                        const typed = query.toLocaleLowerCase("en-GB");
                        const named = (language: Language) => language.name.toLocaleLowerCase("en-GB");
                        const found = unpicked.filter(language => named(language).includes(typed));

                        return [
                            ...found.filter(language => named(language).startsWith(typed)),
                            ...found.filter(language => !named(language).startsWith(typed)),
                        ];
                    }}
                    describe={language => ({ id: language.code, label: language.name })}
                    onSelect={language => {
                        onChange({ ...value, storyLanguages: [...value.storyLanguages, language.code] });
                    }}
                />
                {value.storyLanguages.length > 0 && (
                    <ul className={styles.pills} aria-label="Languages you see">
                        {value.storyLanguages.map(code => (
                            <li key={code}>
                                <Button
                                    size="small"
                                    aria-label={`Stop showing stories in ${languageName(code, languages)}`}
                                    onClick={() => {
                                        onChange({
                                            ...value,
                                            storyLanguages: value.storyLanguages.filter(other => other !== code),
                                        });
                                    }}
                                >
                                    {languageName(code, languages)} <span aria-hidden="true">✕</span>
                                </Button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </div>
    );
}
