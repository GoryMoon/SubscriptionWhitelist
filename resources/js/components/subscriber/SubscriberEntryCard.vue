<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { CheckIcon, PencilIcon, RefreshCwIcon, Trash2Icon, XIcon } from '@lucide/vue';
import { type ComponentPublicInstance, nextTick, ref } from 'vue';
import TwitchHandleLink from '@/components/TwitchHandleLink.vue';
import UserAvatar from '@/components/UserAvatar.vue';
import MinecraftIcon from '@/components/icons/MinecraftIcon.vue';
import SteamIcon from '@/components/icons/SteamIcon.vue';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Spinner } from '@/components/ui/spinner';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import type { SteamAccount, SubscriberEntry } from '@/types';

const props = withDefaults(
    defineProps<{
        entry: SubscriberEntry;
        steam: SteamAccount | null;
        busyGlobal?: boolean;
    }>(),
    {
        busyGlobal: false,
    },
);

const editing = ref(false);
const editInput = ref<ComponentPublicInstance | null>(null);
const editForm = useForm({ username: '' });
const rechecking = ref(false);
const togglingSteam = ref(false);
const deleting = ref(false);

async function startEdit(): Promise<void> {
    if (!props.entry.valid) {
        return;
    }
    editing.value = true;
    editForm.clearErrors();
    editForm.username = props.entry.username;
    await nextTick();
    (editInput.value?.$el as HTMLInputElement | undefined)?.focus();
}

function cancelEdit(): void {
    editing.value = false;
    editForm.clearErrors();
    editForm.reset();
}

function saveEdit(): void {
    editForm.patch(`/subscriber/entries/${encodeURIComponent(props.entry.entrySqid)}`, {
        preserveScroll: true,
        onSuccess: () => {
            editing.value = false;
            editForm.reset();
        },
    });
}

function recheckEntry(): void {
    if (rechecking.value || props.busyGlobal) {
        return;
    }
    rechecking.value = true;
    router.post(
        '/subscriber/recheck',
        { entrySqid: props.entry.entrySqid },
        {
            preserveScroll: true,
            onFinish: () => {
                rechecking.value = false;
            },
        },
    );
}

function linkSteam(): void {
    togglingSteam.value = true;
    router.post(
        `/subscriber/entries/${encodeURIComponent(props.entry.entrySqid)}/steam`,
        {},
        {
            preserveScroll: true,
            onFinish: () => {
                togglingSteam.value = false;
            },
        },
    );
}

function unlinkSteam(): void {
    togglingSteam.value = true;
    router.delete(`/subscriber/entries/${encodeURIComponent(props.entry.entrySqid)}/steam`, {
        preserveScroll: true,
        onFinish: () => {
            togglingSteam.value = false;
        },
    });
}

function removeEntry(): void {
    deleting.value = true;
    router.delete(`/subscriber/entries/${encodeURIComponent(props.entry.entrySqid)}`, {
        preserveScroll: true,
        onFinish: () => {
            deleting.value = false;
        },
    });
}

function formatDate(raw: string | null): string {
    if (!raw) {
        return '';
    }
    const parsed = new Date(raw);
    if (Number.isNaN(parsed.getTime())) {
        return raw;
    }
    return parsed.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}
</script>

<template>
    <Card class="flex flex-col">
        <CardHeader class="flex flex-row items-start justify-between gap-3">
            <div class="flex min-w-0 items-center gap-3">
                <UserAvatar :src="entry.channelAvatarUrl" :name="entry.channelDisplayName || entry.channelName" />
                <div class="min-w-0">
                    <CardTitle class="truncate text-base">
                        {{ entry.channelDisplayName || entry.channelName }}
                    </CardTitle>
                    <TwitchHandleLink
                        v-if="entry.channelName"
                        :name="entry.channelName"
                        class="text-xs text-muted-foreground"
                    />
                </div>
            </div>
            <Badge v-if="!entry.channelEnabled" variant="secondary">Paused</Badge>
        </CardHeader>

        <CardContent class="flex flex-1 flex-col gap-4">
            <div class="flex flex-wrap items-center gap-1.5">
                <Badge v-if="entry.valid" variant="success">Subscribed</Badge>
                <Tooltip v-else-if="entry.inGracePeriod">
                    <TooltipTrigger as-child>
                        <Badge variant="warning">Grace Period</Badge>
                    </TooltipTrigger>
                    <TooltipContent>Still allowed until {{ formatDate(entry.gracePeriodEndsAt) }}</TooltipContent>
                </Tooltip>
                <Badge v-else variant="destructive">Expired</Badge>

                <Tooltip v-if="entry.minecraftUsername">
                    <TooltipTrigger as-child>
                        <Badge variant="success">
                            <MinecraftIcon />
                            MC Verified
                        </Badge>
                    </TooltipTrigger>
                    <TooltipContent class="max-w-none font-mono text-xs whitespace-nowrap">
                        {{ entry.minecraftUsername }} - {{ entry.minecraftUuid }}
                    </TooltipContent>
                </Tooltip>
                <Badge v-else variant="secondary">
                    <MinecraftIcon />
                    Unverified
                </Badge>

                <Badge v-if="entry.steamLinked" variant="success">
                    <SteamIcon />
                    Steam Linked
                </Badge>
            </div>

            <Field :data-invalid="Boolean(editForm.errors.username) || undefined">
                <FieldLabel
                    :for="`entry-username-${entry.entrySqid}`"
                    class="text-xs font-medium text-muted-foreground"
                >
                    Allowlisted Username
                </FieldLabel>
                <form v-if="editing" class="flex flex-col gap-2" @submit.prevent="saveEdit">
                    <InputGroup>
                        <InputGroupInput
                            :id="`entry-username-${entry.entrySqid}`"
                            ref="editInput"
                            v-model="editForm.username"
                            :disabled="editForm.processing"
                            :aria-invalid="Boolean(editForm.errors.username) || undefined"
                            class="font-mono"
                            @keydown.escape="cancelEdit"
                        />
                        <InputGroupAddon align="inline-end">
                            <InputGroupButton
                                type="submit"
                                size="icon-xs"
                                :disabled="editForm.processing"
                                title="Save"
                                aria-label="Save username"
                            >
                                <Spinner v-if="editForm.processing" />
                                <CheckIcon v-else />
                            </InputGroupButton>
                            <InputGroupButton
                                type="button"
                                size="icon-xs"
                                :disabled="editForm.processing"
                                title="Cancel"
                                aria-label="Cancel edit"
                                @click="cancelEdit"
                            >
                                <XIcon />
                            </InputGroupButton>
                        </InputGroupAddon>
                    </InputGroup>
                    <FieldError v-if="editForm.errors.username">{{ editForm.errors.username }}</FieldError>
                </form>
                <InputGroup
                    v-else
                    :class="entry.valid ? 'bg-muted/40' : 'cursor-not-allowed bg-input/50 opacity-60 dark:bg-input/80'"
                    :aria-disabled="!entry.valid || undefined"
                >
                    <span
                        :class="[
                            'min-w-0 flex-1 truncate px-2.5 font-mono text-sm',
                            entry.valid ? 'text-foreground' : 'text-muted-foreground',
                        ]"
                    >
                        {{ entry.username }}
                    </span>
                    <InputGroupAddon v-if="entry.valid" align="inline-end">
                        <InputGroupButton
                            type="button"
                            size="icon-xs"
                            title="Edit username"
                            aria-label="Edit username"
                            @click="startEdit"
                        >
                            <PencilIcon />
                        </InputGroupButton>
                    </InputGroupAddon>
                    <InputGroupAddon v-else align="inline-end">
                        <Tooltip>
                            <TooltipTrigger as-child>
                                <span class="inline-flex">
                                    <InputGroupButton
                                        type="button"
                                        size="icon-xs"
                                        disabled
                                        aria-label="Active subscription required to edit"
                                    >
                                        <PencilIcon />
                                    </InputGroupButton>
                                </span>
                            </TooltipTrigger>
                            <TooltipContent>Active subscription required to edit</TooltipContent>
                        </Tooltip>
                    </InputGroupAddon>
                </InputGroup>
            </Field>
        </CardContent>

        <CardFooter class="mt-auto flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
                <Button variant="outline" size="sm" :disabled="rechecking || busyGlobal" @click="recheckEntry">
                    <Spinner v-if="rechecking" data-icon="inline-start" />
                    <RefreshCwIcon v-else data-icon="inline-start" />
                    Re-check
                </Button>

                <template v-if="steam">
                    <Button
                        v-if="entry.steamLinked"
                        variant="outline"
                        size="sm"
                        :disabled="togglingSteam"
                        @click="unlinkSteam"
                    >
                        <Spinner v-if="togglingSteam" data-icon="inline-start" />
                        <SteamIcon v-else data-icon="inline-start" />
                        Unlink Steam
                    </Button>
                    <Button v-else variant="outline" size="sm" :disabled="togglingSteam" @click="linkSteam">
                        <Spinner v-if="togglingSteam" data-icon="inline-start" />
                        <SteamIcon v-else data-icon="inline-start" />
                        Link Steam
                    </Button>
                </template>
                <Button v-else as-child variant="outline" size="sm">
                    <a href="/auth/steam/link?return=/subscriber">
                        <SteamIcon data-icon="inline-start" />
                        Connect Steam
                    </a>
                </Button>
            </div>

            <AlertDialog>
                <AlertDialogTrigger as-child>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        class="text-muted-foreground hover:text-destructive"
                        :disabled="deleting"
                        title="Remove entry"
                        aria-label="Remove entry"
                    >
                        <Spinner v-if="deleting" />
                        <Trash2Icon v-else />
                    </Button>
                </AlertDialogTrigger>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Remove allowlist entry?</AlertDialogTitle>
                        <AlertDialogDescription>
                            This removes
                            <span class="font-mono font-medium text-foreground">{{ entry.username }}</span>
                            from
                            <span class="font-medium text-foreground">{{
                                entry.channelDisplayName || entry.channelName
                            }}</span
                            >&rsquo;s allowlist.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                        <AlertDialogAction variant="destructive" @click="removeEntry">Remove</AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </CardFooter>
    </Card>
</template>
