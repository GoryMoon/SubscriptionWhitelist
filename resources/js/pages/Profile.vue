<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { AlertTriangleIcon, DownloadIcon, ExternalLinkIcon, ShieldIcon, Trash2Icon } from '@lucide/vue';
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import PatreonIcon from '@/components/icons/PatreonIcon.vue';
import SteamIcon from '@/components/icons/SteamIcon.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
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
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Field, FieldContent, FieldDescription, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Separator } from '@/components/ui/separator';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/AppLayout.vue';
import { safeExternalUrl } from '@/lib/url';
import type { PatreonAccount, ProfileUser, SteamAccount } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    user: ProfileUser;
    steam: SteamAccount | null;
    patreon: PatreonAccount | null;
    entryCount: number;
    hasOwnedChannel: boolean;
    ownedChannelEntryCount: number;
    hasManagedChannels: boolean;
}>();

const deleteDialogOpen = ref(false);
const confirmLogin = ref('');
const keepAuditUsername = ref(false);
const exporting = ref(false);
const deleting = ref(false);
const unlinkingSteam = ref(false);
const unlinkingPatreon = ref(false);

const steamProfileHref = computed(() => safeExternalUrl(props.steam?.profileUrl));
const patreonHref = computed(() => safeExternalUrl(props.patreon?.url));
const avatarSrc = computed(() => safeExternalUrl(props.user.avatarUrl));
const initials = computed(() => (props.user.displayName || props.user.name || 'U').slice(0, 2).toUpperCase());

const canConfirmDelete = computed(() => confirmLogin.value.trim() === props.user.name);

const joinedDate = computed(() => {
    const parsed = new Date(props.user.createdAt);
    if (Number.isNaN(parsed.getTime())) {
        return props.user.createdAt;
    }
    return parsed.toLocaleDateString(undefined, { dateStyle: 'medium' });
});

function unlinkSteam(): void {
    unlinkingSteam.value = true;
    router.delete('/auth/steam/unlink', {
        onFinish: () => {
            unlinkingSteam.value = false;
        },
    });
}

function unlinkPatreon(): void {
    unlinkingPatreon.value = true;
    router.delete('/auth/patreon/unlink', {
        onFinish: () => {
            unlinkingPatreon.value = false;
        },
    });
}

function deleteAccount(): void {
    if (!canConfirmDelete.value || deleting.value) {
        return;
    }
    deleting.value = true;
    router.delete('/profile', {
        data: { keepAuditUsername: keepAuditUsername.value },
        onFinish: () => {
            deleting.value = false;
        },
    });
}

async function downloadExport(): Promise<void> {
    if (exporting.value) {
        return;
    }
    exporting.value = true;
    try {
        const response = await fetch('/profile/export', { credentials: 'same-origin' });
        if (response.status === 429) {
            toast.error('Too many export requests. Please wait a minute and try again.');
            return;
        }
        if (!response.ok) {
            toast.error('Could not generate your data export. Please try again.');
            return;
        }

        const disposition = response.headers.get('Content-Disposition') ?? '';
        const match = disposition.match(/filename="([^"]+)"/);
        const filename = match?.[1] || 'sublist-data-export.zip';

        const blob = await response.blob();
        const objectUrl = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = objectUrl;
        link.download = filename;
        document.body.appendChild(link);
        link.click();
        link.remove();
        URL.revokeObjectURL(objectUrl);

        toast.success('Your data export (.zip) is ready.');
    } catch {
        toast.error('Could not download your data export. Please check your connection and try again.');
    } finally {
        exporting.value = false;
    }
}

function onDeleteOpenChange(open: boolean): void {
    deleteDialogOpen.value = open;
    if (!open) {
        confirmLogin.value = '';
        keepAuditUsername.value = false;
    }
}
</script>

<template>
    <div class="flex flex-col gap-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="flex items-center gap-4">
                <Avatar size="lg">
                    <AvatarImage v-if="avatarSrc" :src="avatarSrc" :alt="user.displayName" />
                    <AvatarFallback>{{ initials }}</AvatarFallback>
                </Avatar>
                <div class="flex flex-col gap-1.5">
                    <div class="flex flex-wrap items-center gap-2">
                        <h1 class="text-3xl font-bold tracking-tight">{{ user.displayName }}</h1>
                        <Badge v-if="user.isBroadcaster" variant="default">Broadcaster</Badge>
                        <Badge v-if="user.isAdmin" variant="outline">
                            <ShieldIcon />
                            Admin
                        </Badge>
                    </div>
                    <div class="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                        <a
                            :href="`https://twitch.tv/${user.name}`"
                            target="_blank"
                            rel="noopener noreferrer"
                            class="inline-flex items-center gap-1 transition-colors hover:text-primary"
                        >
                            <TwitchIcon class="size-3.5" />
                            <span>@{{ user.name }}</span>
                            <ExternalLinkIcon class="size-3" />
                        </a>
                        <span>-</span>
                        <span>Joined {{ joinedDate }}</span>
                    </div>
                </div>
            </div>
        </div>

        <Card>
            <CardHeader>
                <CardTitle>Connected Accounts</CardTitle>
                <CardDescription>Manage the external identities tied to your Sublist account.</CardDescription>
            </CardHeader>

            <CardContent class="flex flex-col gap-5">
                <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                    <div class="flex items-start gap-3">
                        <div
                            class="flex size-9 shrink-0 items-center justify-center rounded-md border border-border bg-muted text-primary"
                        >
                            <TwitchIcon class="size-4" />
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <div class="flex items-center gap-2">
                                <span class="text-sm font-medium">Twitch</span>
                                <Badge variant="success">Connected</Badge>
                            </div>
                            <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                                <span class="text-xs text-muted-foreground">@{{ user.name }}</span>
                                <span>-</span>
                                <span>ID <span class="font-mono">{{ user.uid }}</span></span>
                            </div>
                        </div>
                    </div>
                    <Button v-if="user.channelTokenInvalid" as-child variant="destructive" size="sm">
                        <a href="/auth/twitch/redirect">Reconnect</a>
                    </Button>
                </div>

                <Separator />

                <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                    <div class="flex items-start gap-3">
                        <div
                            class="flex size-9 shrink-0 items-center justify-center rounded-md border border-border bg-muted text-foreground"
                        >
                            <SteamIcon class="size-4" />
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <div class="flex items-center gap-2">
                                <span class="text-sm font-medium">Steam</span>
                                <Badge :variant="steam ? 'success' : 'secondary'">
                                    {{ steam ? 'Linked' : 'Not linked' }}
                                </Badge>
                            </div>
                            <template v-if="steam">
                                <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                                    <a
                                        v-if="steamProfileHref"
                                        :href="steamProfileHref"
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        class="inline-flex items-center gap-1 text-foreground underline-offset-4 hover:text-primary hover:underline"
                                    >
                                        {{ steam.name }}
                                        <ExternalLinkIcon class="size-3" />
                                    </a>
                                    <span v-else class="text-foreground">{{ steam.name }}</span>
                                    <span>-</span>
                                    <span>ID <span class="font-mono">{{ steam.steamId }}</span></span>
                                </div>
                            </template>
                            <span v-else class="text-xs text-muted-foreground">
                                Link Steam to include your SteamID64 on supported server allowlists.
                            </span>
                        </div>
                    </div>

                    <div class="flex items-center gap-2">
                        <Button v-if="!steam" as-child variant="outline" size="sm">
                            <a href="/auth/steam/link">Link Steam</a>
                        </Button>
                        <AlertDialog v-else>
                            <AlertDialogTrigger as-child>
                                <Button variant="outline" size="sm" :disabled="unlinkingSteam">
                                    <Spinner v-if="unlinkingSteam" data-icon="inline-start" />
                                    Unlink
                                </Button>
                            </AlertDialogTrigger>
                            <AlertDialogContent>
                                <AlertDialogHeader>
                                    <AlertDialogTitle>Unlink Steam account?</AlertDialogTitle>
                                    <AlertDialogDescription>
                                        Your SteamID64 (<span class="font-mono">{{ steam.steamId }}</span>) will be
                                        removed from Sublist and affected allowlists will be refreshed.
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                                    <AlertDialogAction @click="unlinkSteam">Unlink Steam</AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                    </div>
                </div>

                <template v-if="user.isBroadcaster">
                    <Separator />

                    <div class="flex flex-col gap-3">
                        <div class="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                            <div class="flex items-start gap-3">
                                <div
                                    class="flex size-9 shrink-0 items-center justify-center rounded-md border border-border bg-muted text-foreground"
                                >
                                    <PatreonIcon class="size-4" />
                                </div>
                                <div class="flex flex-col gap-0.5">
                                    <div class="flex flex-wrap items-center gap-2">
                                        <span class="text-sm font-medium">Patreon</span>
                                        <Badge
                                            :variant="
                                                !patreon
                                                    ? 'secondary'
                                                    : !patreon.tokenValid
                                                      ? 'destructive'
                                                      : patreon.needsCampaign
                                                        ? 'warning'
                                                        : 'success'
                                            "
                                        >
                                            {{
                                                !patreon
                                                    ? 'Not linked'
                                                    : !patreon.tokenValid
                                                      ? 'Reconnect required'
                                                      : patreon.needsCampaign
                                                        ? 'Campaign needed'
                                                        : 'Linked'
                                            }}
                                        </Badge>
                                    </div>
                                    <template v-if="patreon">
                                        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                                            <a
                                                v-if="patreonHref"
                                                :href="patreonHref"
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                class="inline-flex items-center gap-1 text-foreground underline-offset-4 hover:text-primary hover:underline"
                                            >
                                                {{ patreon.vanity || `Campaign ${patreon.campaignId}` }}
                                                <ExternalLinkIcon class="size-3" />
                                            </a>
                                            <span v-else-if="patreon.campaignId" class="font-mono">
                                                Campaign {{ patreon.campaignId }}
                                            </span>
                                            <span v-else>No campaign selected yet.</span>
                                        </div>
                                    </template>
                                    <span v-else class="text-xs text-muted-foreground">
                                        Connect Patreon to serve supporter allowlists alongside Twitch.
                                    </span>
                                </div>
                            </div>

                            <div class="flex flex-wrap items-center gap-2">
                                <Button v-if="!patreon" as-child variant="outline" size="sm">
                                    <a href="/auth/patreon/link">Link Patreon</a>
                                </Button>
                                <template v-else>
                                    <Button v-if="!patreon.tokenValid" as-child variant="destructive" size="sm">
                                        <a href="/auth/patreon/link">Reconnect</a>
                                    </Button>
                                    <Button as-child variant="outline" size="sm">
                                        <Link href="/profile/patreon/campaigns">
                                            {{ patreon.needsCampaign ? 'Select campaign' : 'Change campaign' }}
                                        </Link>
                                    </Button>
                                    <AlertDialog>
                                        <AlertDialogTrigger as-child>
                                            <Button variant="outline" size="sm" :disabled="unlinkingPatreon">
                                                <Spinner v-if="unlinkingPatreon" data-icon="inline-start" />
                                                Unlink
                                            </Button>
                                        </AlertDialogTrigger>
                                        <AlertDialogContent>
                                            <AlertDialogHeader>
                                                <AlertDialogTitle>Unlink Patreon account?</AlertDialogTitle>
                                                <AlertDialogDescription>
                                                    Patreon allowlist endpoints for your channel will stop returning
                                                    supporters until you link a Patreon account again.
                                                </AlertDialogDescription>
                                            </AlertDialogHeader>
                                            <AlertDialogFooter>
                                                <AlertDialogCancel>Cancel</AlertDialogCancel>
                                                <AlertDialogAction @click="unlinkPatreon"
                                                    >Unlink Patreon</AlertDialogAction
                                                >
                                            </AlertDialogFooter>
                                        </AlertDialogContent>
                                    </AlertDialog>
                                </template>
                            </div>
                        </div>

                        <Alert v-if="patreon && patreon.needsCampaign" variant="warning">
                            <AlertTriangleIcon />
                            <AlertTitle>Select a Patreon campaign</AlertTitle>
                            <AlertDescription>
                                Choose which campaign Sublist should read supporters from to activate your Patreon
                                endpoints.
                            </AlertDescription>
                        </Alert>
                    </div>
                </template>
            </CardContent>
        </Card>

        <Card>
            <CardHeader>
                <CardTitle>Data &amp; Privacy</CardTitle>
                <CardDescription>
                    Download a machine-readable copy of your personal data under GDPR Article 20.
                </CardDescription>
            </CardHeader>
            <CardContent class="flex flex-col gap-4">
                <p class="text-sm text-muted-foreground">
                    Your export is packaged as a UTF-8 <code class="font-mono text-foreground">.zip</code> archive
                    containing <code class="font-mono text-foreground">account.json</code>, CSV files for your allowlist
                    entries, channel memberships, and audit actions you performed, plus a
                    <code class="font-mono text-foreground">README.txt</code> guide. OAuth tokens and other users&rsquo;
                    personal data are excluded.
                </p>
                <div class="flex flex-wrap items-center gap-3">
                    <Button variant="outline" :disabled="exporting" @click="downloadExport">
                        <Spinner v-if="exporting" data-icon="inline-start" />
                        <DownloadIcon v-else data-icon="inline-start" />
                        {{ exporting ? 'Preparing export...' : 'Download data export (.zip)' }}
                    </Button>
                    <Link
                        href="/privacy"
                        class="text-sm text-muted-foreground underline underline-offset-4 transition-colors hover:text-primary"
                    >
                        View Privacy Policy
                    </Link>
                </div>
            </CardContent>
        </Card>

        <Card class="border-destructive/40">
            <CardHeader>
                <CardTitle class="text-destructive">Danger Zone</CardTitle>
                <CardDescription>
                    Permanently delete your Sublist account and revoke your Twitch OAuth access.
                </CardDescription>
            </CardHeader>
            <CardContent class="flex flex-col gap-4">
                <ul class="flex list-disc flex-col gap-1 pl-5 text-sm text-muted-foreground">
                    <li>
                        Removes <strong class="text-foreground">{{ entryCount }}</strong> subscriber
                        {{ entryCount === 1 ? 'entry' : 'entries' }} from allowlists you joined.
                    </li>
                    <li v-if="hasOwnedChannel">
                        Deletes your broadcaster channel and all
                        <strong class="text-foreground">{{ ownedChannelEntryCount }}</strong> allowlist
                        {{ ownedChannelEntryCount === 1 ? 'entry' : 'entries' }} on it.
                    </li>
                    <li>Deletes linked Steam and Patreon connections and revokes your Twitch access token.</li>
                </ul>

                <div>
                    <Dialog :open="deleteDialogOpen" @update:open="onDeleteOpenChange">
                        <DialogTrigger as-child>
                            <Button variant="destructive">
                                <Trash2Icon data-icon="inline-start" />
                                Delete Account
                            </Button>
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Delete your account permanently?</DialogTitle>
                                <DialogDescription>
                                    This action cannot be undone. Type your Twitch login name
                                    <span class="font-mono font-medium text-foreground">{{ user.name }}</span>
                                    to confirm.
                                </DialogDescription>
                            </DialogHeader>

                            <form class="flex flex-col gap-4" @submit.prevent="deleteAccount">
                                <FieldGroup>
                                    <Field>
                                        <FieldLabel for="confirm-login">Twitch login name</FieldLabel>
                                        <Input id="confirm-login" v-model="confirmLogin" :placeholder="user.name" />
                                        <FieldDescription>Must match exactly: {{ user.name }}</FieldDescription>
                                    </Field>
                                    <Field v-if="hasManagedChannels" orientation="horizontal">
                                        <Checkbox id="keep-audit-username" v-model="keepAuditUsername" />
                                        <FieldContent>
                                            <FieldLabel for="keep-audit-username">
                                                Keep my Twitch username in channel audit logs
                                            </FieldLabel>
                                            <FieldDescription>
                                                Leave unchecked to anonymize your username in audit logs for channels
                                                you manage.
                                            </FieldDescription>
                                        </FieldContent>
                                    </Field>
                                </FieldGroup>

                                <DialogFooter>
                                    <Button type="button" variant="outline" @click="onDeleteOpenChange(false)">
                                        Cancel
                                    </Button>
                                    <Button
                                        type="submit"
                                        variant="destructive"
                                        :disabled="!canConfirmDelete || deleting"
                                    >
                                        <Spinner v-if="deleting" data-icon="inline-start" />
                                        {{ deleting ? 'Deleting...' : 'Delete account' }}
                                    </Button>
                                </DialogFooter>
                            </form>
                        </DialogContent>
                    </Dialog>
                </div>
            </CardContent>
        </Card>
    </div>
</template>
