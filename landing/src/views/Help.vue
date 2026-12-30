<template>
    <article class="mx-auto max-w-3xl px-4 py-12 sm:px-6 sm:py-16">
        <p class="eyebrow">FAQ</p>
        <h1 class="mt-4 text-4xl font-bold tracking-[-0.03em] sm:text-5xl">
            Frequently Asked Questions
        </h1>
        <div class="mt-10 divide-y divide-gray-800 border-y border-gray-800">
            <FAQ v-for="e in faq" :key="e.question" v-bind="e" />
        </div>
    </article>
</template>

<script setup lang="ts">
import FAQ from '@/components/FAQ.vue';
import { usePage } from '@/page';

usePage(
    '/help',
    'Dumpus help: your Discord data package, privacy and premium',
    'How to get your Discord data package and open it in Dumpus, what to do when the link has expired or stats are missing, and what happens to your data.'
);

const faq: { question: string; answer: string }[] = [
    {
        question: 'How are statistics calculated?',
        answer: `
Thanks to the GDPR in Europe, Discord has to let you download your data. This
data package has your messages, servers, activity and more, and Dumpus counts
what's in it. If you paste the link from Discord's email, our server reads the
package, then deletes it. If you open the zip file, your own device reads it.`,
    },
    {
        question: 'How can I get my Discord Data Package?',
        answer: `
You can get your Discord Data Package by following these steps:

1. Open Discord on your phone or computer.
2. Go to the User Settings.
3. Go to the "Data & Privacy" tab.
4. Press "Request Data" ("Request all of my data" on a phone).
5. Tick "Account", "Your Activity", "Messages" and "Servers", and confirm.

Discord then emails you a link. [Here's the whole guide](/discord-stats).`,
    },
    {
        question: 'Can I see my statistics before I receive my data package?',
        answer: `
You need to wait for your package, which Discord may take up to 30 days to send.
In the meantime, you can look around Dumpus with its demo: it's one of the ways
to start, next to the link.`,
    },
    {
        question: 'Is the app completely free?',
        answer: `
TLDR; our app is free and has an optional premium version.

We share our entire source code on GitHub along with instructions on how to build the
app yourself (for both classic and premium versions). You can technically build the app
yourself, and execute the window.setPremium(true) shortcut to bypass the Supporter
payment.

Please, only do this if you are using your own API server. If you are using our servers
to make the calculations, consider supporting us by buying the Supporter version.`,
    },
    {
        question: "How can I be sure my data won't be stolen?",
        answer: `
Our entire source code is on GitHub, so anyone can check what Dumpus does with it, or
run their own server.

On ours, the package is deleted once it's read. We keep your statistics, encrypted with
a key from your link that we don't keep, so we can't read them. They're deleted after 90
days, or as soon as you delete your package in the settings.`,
    },
    {
        question: 'My stats are incorrect or incomplete?',
        answer: `
This often happens to people who turned off "Use data to improve Discord", in their
Discord settings under "Data & Privacy": Discord then doesn't record their activity. It
also happens when a box wasn't ticked while asking for the package.`,
    },
    {
        question: 'I found an old package and the link expired, can I import it?',
        answer: `
Yes, if you still have the zip file. In Dumpus, pick "Open your package file" instead of
the link, and choose it.

If you only have the link, you need to ask Discord for a new package: a link stops
working after 30 days.`,
    },
    {
        question: 'Why Dumpus?',
        answer: `
Wumpus is Discord's mascot, and a Data Dump is a file containing a large amount of data.
We combined the two words to create Dumpus.`,
    },
    {
        question: 'Do you have a Discord server?',
        answer: `
Yes, we have a Discord server. You can join it by clicking [here](https://androz2091.fr/discord).`,
    },
];
</script>
