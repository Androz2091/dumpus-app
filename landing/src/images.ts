const webp = import.meta.glob<string>('./assets/img/{cards,app}/*.webp', {
    eager: true,
    import: 'default',
});
const png = import.meta.glob<string>('./assets/img/{cards,app}/*.png', {
    eager: true,
    import: 'default',
});

/** A card or a screen of the app, for eg. `cards/01-cover`. */
export const image = (path: string) => ({
    webp: webp[`./assets/img/${path}.webp`],
    png: png[`./assets/img/${path}.png`],
});
