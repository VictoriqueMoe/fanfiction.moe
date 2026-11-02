import { useParams } from "react-router";
import { useTheme } from "../../hooks/useTheme";
import { BookshelfStory } from "./BookshelfStory";
import { LibraryStory } from "./LibraryStory";
import { StoryGate } from "./StoryGate";

export function StoryPage() {
    const { workId = "" } = useParams();
    const { look } = useTheme();

    return (
        <StoryGate workId={workId}>
            {work => (look === "bookshelf" ? <BookshelfStory work={work} /> : <LibraryStory work={work} />)}
        </StoryGate>
    );
}
