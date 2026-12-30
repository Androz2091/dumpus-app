<template>
    <article class="mx-auto max-w-3xl px-4 py-12 sm:px-6 sm:py-16">
        <p class="eyebrow">Guide</p>
        <h1 class="mt-4 text-4xl font-bold tracking-[-0.03em] sm:text-5xl">
            Discord Wrapped, any time of the year
        </h1>
        <p class="mt-6 text-lg leading-relaxed text-gray-300">
            Discord's version of Spotify Wrapped is called Checkpoint, and it's only there in
            December and January. Dumpus makes you a recap whenever you want, for any period.
        </p>
        <ul class="mt-10 grid grid-cols-3 gap-3 sm:gap-6">
            <li v-for="card in cards" :key="card.name">
                <picture>
                    <source :srcset="card.webp" type="image/webp" />
                    <img
                        :src="card.png"
                        :alt="card.alt"
                        width="720"
                        height="1280"
                        decoding="async"
                        class="h-auto w-full rounded-[4%/2.25%] shadow-[0_0_0_1px_rgba(255,255,255,0.06)]"
                    />
                </picture>
            </li>
        </ul>
        <p class="mt-4 text-sm text-gray-500">Dumpus cards from a made-up account.</p>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">Checkpoint, Discord's own recap</h2>
        <p class="mt-6 text-lg leading-relaxed text-gray-300">
            Checkpoint 2026 is open from December 8, 2026 to January 15, 2027. Click your avatar at
            the bottom left of Discord, or tap it at the bottom of the app on a phone, then pick
            "Checkpoint 2026".
        </p>
        <p class="mt-4 text-lg leading-relaxed text-gray-300">
            Not there? Update Discord and restart it. If it shows Discord's numbers instead of
            yours, you weren't active enough this year, or you've turned off data personalization in
            Discord's settings.
        </p>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">Your recap with Dumpus</h2>
        <p class="mt-6 text-lg leading-relaxed text-gray-300">
            Dumpus draws nine cards to save or post: your messages, your top friends and servers,
            your busiest hour, your time on Discord and more. Pick the last 4 weeks, 6 months or
            year, or everything since you joined.
        </p>
        <p class="mt-4 text-lg leading-relaxed text-gray-300">
            It reads the data package Discord sends you when you ask for it.
            <router-link to="/discord-stats" class="text-brand-300 underline hover:text-brand-200"
                >Here's how to get yours</router-link
            >. Missed Checkpoint? The package has your whole history, so your year is in it too.
        </p>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">Side by side</h2>
        <div class="mt-6 overflow-x-auto">
            <table class="w-full text-left text-gray-300">
                <thead class="text-white">
                    <tr class="border-b border-gray-700">
                        <td class="py-3 pr-4"></td>
                        <th scope="col" class="py-3 pr-4 font-semibold">Checkpoint</th>
                        <th scope="col" class="py-3 font-semibold">Dumpus</th>
                    </tr>
                </thead>
                <tbody>
                    <tr
                        v-for="[name, checkpoint, dumpus] in comparison"
                        :key="name"
                        class="border-b border-gray-800 align-top"
                    >
                        <th scope="row" class="py-3 pr-4 font-medium text-white">{{ name }}</th>
                        <td class="py-3 pr-4">{{ checkpoint }}</td>
                        <td class="py-3">{{ dumpus }}</td>
                    </tr>
                </tbody>
            </table>
        </div>
        <p class="mt-4 text-sm text-gray-500">
            Dumpus isn't made by Discord. Checkpoint as described by
            <a
                href="https://support.discord.com/hc/en-us/articles/36415877391511"
                class="underline hover:text-gray-300"
                >Discord's help page</a
            >
            in December 2026.
        </p>

        <GetDumpus title="Get your recap" class="mt-16" />
    </article>
</template>

<script setup lang="ts">
import GetDumpus from '@/components/GetDumpus.vue';
import { image } from '@/images';
import { usePage } from '@/page';

usePage(
    '/discord-wrapped',
    'Discord Wrapped: how to get yours, any time of the year',
    "Discord's own recap, Checkpoint, closes in mid-January. Dumpus makes your Discord recap for any period: your messages, top friends, servers and hours, for free."
);

const cards = [
    ['01-cover', 'Cover card: 7 years of Discord, unpacked, for Nova'],
    ['03-top-dms', 'Top DMs card: Maya first with 15,118 messages, then four more friends'],
    ['08-summary', 'Summary card: the main numbers, top DMs and top servers'],
].map(([name, alt]) => ({ name, alt, ...image(`cards/${name}`) }));

const comparison = [
    ['Open', 'December 8 to January 15', 'All year'],
    ['Period', 'The year', '4 weeks, 6 months, a year or your whole history'],
    ['Friends', 'Your top 3', 'All of them, with a page for each'],
    ['Servers', 'Your top 3', 'All of them, with a page for each'],
    ['Games and emojis', 'Your top 5', 'No'],
    ['Wait', 'None', 'Up to 30 days for your data package'],
];
</script>
