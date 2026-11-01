import type { ComponentProps } from "react";
import { buttonClassName, type ButtonLookProps, pressedClassName } from "./buttonClassName";

export type ButtonProps = ComponentProps<"button"> & ButtonLookProps;

export function Button({ variant = "secondary", size = "medium", className, type = "button", ...rest }: ButtonProps) {
    const pressed = rest["aria-pressed"] === true ? pressedClassName : undefined;

    return <button type={type} className={buttonClassName(variant, size, className, pressed)} {...rest} />;
}
