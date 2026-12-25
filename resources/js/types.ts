export type NavItem = { label: string; href: string };
export type Contact = { whatsapp: string; whatsappTel: string };
export type Site = { nav: NavItem[]; contact: Contact };

export type ImageData = {
    src: string;
    alt?: string;
    focalX?: number;
    focalY?: number;
    width?: number;
    height?: number;
};

export function focalPosition(image: { focalX?: number; focalY?: number }): string | undefined {
    if (image.focalX === undefined || image.focalY === undefined) {
        return undefined;
    }
    return `${image.focalX}% ${image.focalY}%`;
}
