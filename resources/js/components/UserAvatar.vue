<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { computed } from 'vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { safeExternalUrl } from '@/lib/url';

const props = withDefaults(
    defineProps<{
        src?: string | null;
        name: string;
        size?: 'sm' | 'default' | 'lg';
        class?: HTMLAttributes['class'];
    }>(),
    {
        src: null,
        size: 'default',
        class: undefined,
    },
);

const avatarSrc = computed(() => safeExternalUrl(props.src));
const initials = computed(() => (props.name || '?').slice(0, 2).toUpperCase());
</script>

<template>
    <Avatar :size="size" :class="props.class">
        <AvatarImage v-if="avatarSrc" :src="avatarSrc" :alt="name" />
        <AvatarFallback>{{ initials }}</AvatarFallback>
    </Avatar>
</template>
