import { useParams } from "react-router";
import { LibraryStory } from "./LibraryStory";
import { StoryGate } from "./StoryGate";

export function StoryPage() {
    const { workId = "" } = useParams();

    return <StoryGate workId={workId}>{work => <LibraryStory work={work} />}</StoryGate>;
}
