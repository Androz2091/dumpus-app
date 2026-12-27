<template>
    <article class="mx-auto max-w-3xl px-4 py-12 sm:px-6 sm:py-16">
        <p class="eyebrow">Guide</p>
        <h1 class="mt-4 text-4xl font-bold tracking-[-0.03em] sm:text-5xl">
            How to see your Discord stats
        </h1>
        <p class="mt-6 text-lg leading-relaxed text-gray-300">
            Discord has no page that says how many messages you've sent, or who you talk to the
            most. But it keeps the data, and sends it to you if you ask. Dumpus reads it and shows
            you your stats, for free.
        </p>

        <ol class="mt-12 grid gap-10">
            <li v-for="(step, i) in steps" :key="step.title" class="flex gap-4 sm:gap-6">
                <span
                    aria-hidden="true"
                    class="flex size-11 shrink-0 items-center justify-center rounded-xl bg-brand-500/10 text-lg font-bold text-brand-300 ring-1 ring-brand-400/20"
                    >{{ i + 1 }}</span
                >
                <div>
                    <h2 class="mt-1.5 text-2xl font-bold tracking-[-0.02em]">{{ step.title }}</h2>
                    <p class="mt-2 text-lg leading-relaxed text-gray-300">{{ step.text }}</p>
                </div>
            </li>
        </ol>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">What you'll see</h2>
        <ul class="mt-6 list-disc space-y-2 pl-5 text-lg text-gray-300 marker:text-brand-400">
            <li>How many messages you've sent, and how many a day</li>
            <li>Your top friends, groups, servers and channels, with a page for each</li>
            <li>Your hours on Discord and in voice, and who you call the most</li>
            <li>The hours of the day you're most active</li>
        </ul>
        <p class="mt-4 text-lg text-gray-300">
            All of it for the last 4 weeks, 6 months, year, or your whole history.
        </p>
        <ul class="mt-10 grid grid-cols-3 gap-3 sm:gap-6">
            <li v-for="shot in shots" :key="shot.name">
                <picture>
                    <source :srcset="shot.webp" type="image/webp" />
                    <img
                        :src="shot.png"
                        :alt="shot.alt"
                        width="600"
                        height="1298"
                        loading="lazy"
                        decoding="async"
                        class="h-auto w-full"
                    />
                </picture>
            </li>
        </ul>
        <p class="mt-4 text-sm text-gray-500">Screens of a made-up account.</p>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">Without a data package</h2>
        <dl class="mt-6 space-y-6 text-lg leading-relaxed text-gray-300">
            <div>
                <dt class="font-semibold text-white">Your messages in one server</dt>
                <dd>
                    Type <code class="text-brand-200">from:</code> and your username in Discord's
                    search bar. The number of results is how many messages you've sent there.
                </dd>
            </div>
            <div>
                <dt class="font-semibold text-white">Your year</dt>
                <dd>
                    Discord makes a recap in December, called Checkpoint.
                    <router-link
                        to="/discord-wrapped"
                        class="text-brand-300 underline hover:text-brand-200"
                        >How it compares with Dumpus</router-link
                    >.
                </dd>
            </div>
            <div>
                <dt class="font-semibold text-white">A server's stats</dt>
                <dd>
                    Dumpus only shows your own. In Community servers with more than 500 members,
                    Discord has a "Server Insights" page for the people who run them.
                </dd>
            </div>
        </dl>

        <h2 class="mt-16 text-3xl font-bold tracking-[-0.03em]">Is it safe?</h2>
        <p class="mt-6 text-lg leading-relaxed text-gray-300">
            Dumpus isn't made by Discord. It never asks for your password and doesn't touch your
            account: it only reads the package you give it. Its code is open source, and here's
            <router-link to="/#privacy" class="text-brand-300 underline hover:text-brand-200"
                >what happens to your data</router-link
            >.
        </p>

        <GetDumpus title="Get your stats" class="mt-16" />
    </article>
</template>

<script setup lang="ts">
import GetDumpus from '@/components/GetDumpus.vue';
import { image } from '@/images';
import { usePage } from '@/page';

usePage(
    '/discord-stats',
    'How to see your Discord stats: messages, hours, top friends',
    "Discord has no stats page, but it sends you your data if you ask. Here's how to see your messages, top friends, servers and hours in three steps, for free."
);

const steps = [
    {
        title: 'Ask Discord for your data',
        text: 'In Discord, open your settings, then "Data & Privacy", and press "Request Data" ("Request all of my data" on a phone). Tick "Account", "Your Activity", "Messages" and "Servers", and confirm.',
    },
    {
        title: "Wait for Discord's email",
        text: "It has a link to your data package. Discord says it can take up to 30 days, but it's often quicker. Once you have it, the link works for 30 days.",
    },
    {
        title: 'Open it in Dumpus',
        text: "Copy the link of the email's button and paste it in Dumpus, on iPhone, Android or the web. If you've already downloaded the zip, open the file instead.",
    },
];

const shots = [
    ['overview', 'The overview: messages sent, most active DMs and servers'],
    ['top', 'The list of top DMs, with their message counts'],
    ['stats', 'Charts of messages and minutes on Discord over the years'],
].map(([name, alt]) => ({ name, alt, ...image(`app/${name}`) }));
</script>
