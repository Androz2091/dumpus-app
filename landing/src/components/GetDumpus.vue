<template>
    <div
        class="relative isolate overflow-hidden rounded-3xl bg-linear-to-br from-brand-700 via-brand-900 to-gray-950 px-6 py-14 text-center ring-1 ring-brand-400/20 sm:px-12 sm:py-20"
    >
        <img
            src="@/assets/img/facets.svg"
            alt=""
            aria-hidden="true"
            class="absolute inset-0 -z-10 size-full object-cover opacity-80"
        />
        <h2 class="text-4xl font-bold tracking-[-0.03em] sm:text-5xl">{{ title }}</h2>
        <p class="mx-auto mt-4 max-w-xl text-lg text-brand-100">
            Free on iOS, Android and the web. Ask Discord for your data package, and Dumpus does the
            rest.
        </p>
        <StoreBadges class="mt-8 justify-center" />
    </div>
</template>

<script setup lang="ts">
import StoreBadges from '@/components/StoreBadges.vue';

defineProps<{ title: string }>();
</script>
