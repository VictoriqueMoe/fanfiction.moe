import styles from "./PageTurn.module.css";

export type TurnDirection = "forward" | "back";

export type TurnShape = "spread" | "single";

export type PageSnapshot = {
    page: HTMLElement;
    path: readonly number[];
    scrollLeft: number;
    scrollTop: number;
    width: number;
    height: number;
};

type Restore = {
    scroller: Element;
    left: number;
    top: number;
};

type Side = "left" | "right" | "whole";

const TURN_MS = 700;
const TURN_EASING = "cubic-bezier(0.45, 0.05, 0.25, 1)";
const SHADE = 0.85;

function pathTo(root: Element, target: Element): number[] {
    const path: number[] = [];
    let node = target;

    while (node !== root) {
        const parent = node.parentElement;
        if (parent === null) {
            return [];
        }

        path.unshift([...parent.children].indexOf(node));
        node = parent;
    }

    return path;
}

function follow(root: Element, path: readonly number[]): Element | undefined {
    let node: Element | undefined = root;
    for (const index of path) {
        node = node?.children[index];
    }

    return node;
}

export function snapshotPage(page: HTMLElement, scroller: HTMLElement): PageSnapshot {
    const copy = page.cloneNode(true);
    if (!(copy instanceof HTMLElement)) {
        throw new TypeError("a page must clone to an element");
    }

    for (const named of copy.querySelectorAll("[id]")) {
        named.removeAttribute("id");
    }

    return {
        page: copy,
        path: pathTo(page, scroller),
        scrollLeft: scroller.scrollLeft,
        scrollTop: scroller.scrollTop,
        width: page.offsetWidth,
        height: page.offsetHeight,
    };
}

function sheet(snapshot: PageSnapshot | null, side: Side, restores: Restore[]): HTMLElement {
    const face = document.createElement("div");
    face.className = styles.face;

    if (snapshot === null) {
        face.classList.add(styles.blank);
        return face;
    }

    const copy = snapshot.page.cloneNode(true);
    if (!(copy instanceof HTMLElement)) {
        return face;
    }

    Object.assign(copy.style, {
        position: "absolute",
        top: "0",
        left: side === "right" ? `${-snapshot.width / 2}px` : "0",
        width: `${snapshot.width}px`,
        height: `${snapshot.height}px`,
        margin: "0",
        overflow: "hidden",
        animation: "none",
    });
    face.append(copy);

    const scroller = follow(copy, snapshot.path);
    if (scroller !== undefined) {
        restores.push({ scroller, left: snapshot.scrollLeft, top: snapshot.scrollTop });
    }

    return face;
}

function shaded(face: HTMLElement, spineOn: "left" | "right"): HTMLElement {
    const shade = document.createElement("div");
    shade.className = spineOn === "left" ? styles.shadeLeft : styles.shadeRight;
    face.append(shade);

    return shade;
}

export function playPageTurn(
    page: HTMLElement,
    scroller: HTMLElement,
    from: PageSnapshot,
    direction: TurnDirection,
    shape: TurnShape,
): (() => void) | null {
    const host = page.parentElement;
    if (host === null || matchMedia("(prefers-reduced-motion: reduce)").matches) {
        return null;
    }

    const to = snapshotPage(page, scroller);
    const forward = direction === "forward";
    const spread = shape === "spread";
    const restores: Restore[] = [];

    const layer = document.createElement("div");
    layer.className = styles.layer;
    layer.setAttribute("aria-hidden", "true");
    layer.inert = true;
    layer.style.top = `${page.offsetTop}px`;
    layer.style.left = `${page.offsetLeft}px`;
    layer.style.width = `${page.offsetWidth}px`;
    layer.style.height = `${page.offsetHeight}px`;

    const leaf = document.createElement("div");
    leaf.className = styles.leaf;

    let under: HTMLElement | null = null;
    let front: HTMLElement;
    let back: HTMLElement;
    let angles: [number, number];

    if (spread) {
        under = sheet(from, forward ? "left" : "right", restores);
        under.classList.add(forward ? styles.leftHalf : styles.rightHalf);
        leaf.classList.add(
            forward ? styles.rightHalf : styles.leftHalf,
            forward ? styles.hingeLeft : styles.hingeRight,
        );
        front = sheet(from, forward ? "right" : "left", restores);
        back = sheet(to, forward ? "left" : "right", restores);
        angles = forward ? [0, -180] : [0, 180];
    } else {
        leaf.classList.add(styles.hingeLeft);
        if (!forward) {
            under = sheet(from, "whole", restores);
        }
        front = sheet(forward ? from : to, "whole", restores);
        back = sheet(null, "whole", restores);
        angles = forward ? [0, -180] : [-180, 0];
    }

    back.classList.add(styles.backFace);
    const hinge = spread && !forward ? "right" : "left";
    const frontShade = shaded(front, hinge);
    const backShade = shaded(back, hinge === "left" ? "right" : "left");
    leaf.append(front, back);
    if (under !== null) {
        layer.append(under);
    }
    layer.append(leaf);
    host.append(layer);

    for (const restore of restores) {
        restore.scroller.scrollLeft = restore.left;
        restore.scroller.scrollTop = restore.top;
    }

    const timing: KeyframeAnimationOptions = { duration: TURN_MS, easing: TURN_EASING, fill: "forwards" };
    const darkening = [{ opacity: 0 }, { opacity: SHADE, offset: 0.5 }, { opacity: SHADE }];
    const lightening = [{ opacity: SHADE }, { opacity: SHADE, offset: 0.5 }, { opacity: 0 }];
    const reversed = angles[0] !== 0;
    const animations = [
        leaf.animate([{ transform: `rotateY(${angles[0]}deg)` }, { transform: `rotateY(${angles[1]}deg)` }], timing),
        frontShade.animate(reversed ? lightening : darkening, timing),
        backShade.animate(reversed ? darkening : lightening, timing),
    ];

    const stop = () => {
        for (const animation of animations) {
            animation.cancel();
        }
        layer.remove();
    };

    animations[0].finished.then(stop).catch(stop);

    return stop;
}
