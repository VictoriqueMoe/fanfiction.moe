import { parseStoryDraft, type StoryForm } from "../domain/storyDraft";
import { reportPlatformError } from "./errorReporter";

export const STORY_DRAFT_STORAGE_KEY = "ffm-story-draft";

export function readStoryDraft(): StoryForm | null {
    try {
        return parseStoryDraft(localStorage.getItem(STORY_DRAFT_STORAGE_KEY));
    } catch (error) {
        reportPlatformError(error, "storage");

        return null;
    }
}

export function writeStoryDraft(draft: StoryForm): boolean {
    try {
        localStorage.setItem(STORY_DRAFT_STORAGE_KEY, JSON.stringify(draft));

        return true;
    } catch (error) {
        reportPlatformError(error, "storage");

        return false;
    }
}

export function clearStoryDraft(): void {
    try {
        localStorage.removeItem(STORY_DRAFT_STORAGE_KEY);
    } catch (error) {
        reportPlatformError(error, "storage");
    }
}
