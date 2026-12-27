<script setup lang="ts">
import { CheckIcon, CopyIcon, MailIcon } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { ref } from 'vue';
import { Button } from '@/components/ui/button';

const props = defineProps<{
    encodedEmail: string;
}>();

const revealedEmail = ref<string | null>(null);
const { copy, copied } = useClipboard({ source: () => revealedEmail.value ?? '' });

function revealEmail(): void {
    try {
        revealedEmail.value = atob(props.encodedEmail);
    } catch {
        revealedEmail.value = null;
    }
}
</script>

<template>
    <div class="flex flex-wrap items-center gap-2">
        <Button v-if="!revealedEmail" variant="outline" size="sm" @click="revealEmail">
            <MailIcon data-icon="inline-start" />
            Reveal contact email
        </Button>
        <template v-else>
            <a
                :href="`mailto:${revealedEmail}`"
                class="rounded-md border border-border bg-muted px-3 py-1.5 font-mono text-xs text-foreground transition-colors hover:text-primary"
            >
                {{ revealedEmail }}
            </a>
            <Button variant="outline" size="sm" @click="copy()">
                <CheckIcon v-if="copied" data-icon="inline-start" />
                <CopyIcon v-else data-icon="inline-start" />
                {{ copied ? 'Copied' : 'Copy' }}
            </Button>
        </template>
    </div>
</template>
