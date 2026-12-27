import { useHead } from '@unhead/vue';

/** What Google and link previews show of a page, written into its HTML by the build. */
export function usePage(path: string, title: string, description: string) {
    const url = `https://dumpus.app${path}`;
    useHead({
        title,
        link: [{ rel: 'canonical', href: url }],
        meta: [
            { name: 'description', content: description },
            { property: 'og:title', content: title },
            { property: 'og:description', content: description },
            { property: 'og:url', content: url },
        ],
    });
}
