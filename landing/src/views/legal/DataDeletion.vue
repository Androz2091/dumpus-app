<template>
    <article
        class="mx-auto prose max-w-3xl px-4 py-12 prose-invert sm:px-6 sm:py-16 prose-headings:font-bold prose-a:text-brand-300 prose-strong:font-medium prose-code:font-normal"
    >
        <p>
            <strong>Last updated</strong><br />
            March 16th 2024
        </p>
        <h1>Data Deletion</h1>
        <p>There are two ways to delete permanently all your data from our servers:</p>
        <h2>Method 1 (instantaneous)</h2>
        <p>
            Open the Dumpus app, go to your settings and press the "Quit and reset" button. All your
            packages will be deleted from our servers.
        </p>
        <h2>Method 2 (can take a few days)</h2>
        <p>
            Send us an email at <code>contact@dumpus.app</code> with your Package ID. You can get it
            by clicking the card "Package ID" under the "Package details" section in the settings.
            Do not include any other information (such as your Discord Data Package).
        </p>
    </article>
</template>

<script setup lang="ts">
import { usePage } from '@/page';

usePage(
    '/legal/data-deletion',
    'Data Deletion | Dumpus',
    "Two ways to permanently delete your data from Dumpus's servers."
);
</script>
