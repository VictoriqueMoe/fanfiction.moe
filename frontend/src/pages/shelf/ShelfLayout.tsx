import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { type SectionLink, SectionNav } from "../../components/SectionNav/SectionNav";
import styles from "./Shelf.module.css";

const SECTIONS: readonly SectionLink[] = [
    { to: "/shelf", label: "Bookmarks", end: true },
    { to: "/shelf/reading", label: "In progress" },
    { to: "/shelf/finished", label: "Finished" },
    { to: "/shelf/following", label: "Following" },
    { to: "/shelf/series", label: "Your series" },
];

export function ShelfLayout() {
    return (
        <div className={styles.page}>
            <PageTitle
                title="Your shelf"
                lede="Stories you kept, stories you are reading and have finished, writers and stories you follow, and your own series."
            />
            <SectionNav label="Shelf" links={SECTIONS} />
            <HeldOutlet />
        </div>
    );
}
