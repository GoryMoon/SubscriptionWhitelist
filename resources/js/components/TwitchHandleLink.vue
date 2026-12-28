<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { ExternalLinkIcon } from '@lucide/vue';
import { cn } from 'cn';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';

const props = withDefaults(
    defineProps<{
        name: string;
        showIcon?: boolean;
        class?: HTMLAttributes['class'];
    }>(),
    {
        showIcon: false,
        class: undefined,
    },
);
</script>

<template>
    <a
        :href="`https://twitch.tv/${encodeURIComponent(name)}`"
        target="_blank"
        rel="noopener noreferrer"
        :class="cn('inline-flex items-center gap-1 transition-colors hover:text-primary', props.class)"
    >
        <TwitchIcon v-if="showIcon" class="size-3.5" />
        <span>@{{ name }}</span>
        <ExternalLinkIcon class="size-3" />
    </a>
</template>
