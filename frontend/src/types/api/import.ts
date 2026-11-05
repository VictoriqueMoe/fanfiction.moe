export type ImportedStory = {
    id: string;
    title: string;
    chapters: number;
    notes: string[];
};

export type ImportFailure = {
    title: string;
    reason: string;
};

export type ImportResult = {
    format: string;
    stories: ImportedStory[];
    failed: ImportFailure[];
};
