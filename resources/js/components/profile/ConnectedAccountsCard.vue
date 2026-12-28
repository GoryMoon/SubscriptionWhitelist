<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { AlertTriangleIcon, ExternalLinkIcon } from '@lucide/vue';
import { computed, ref } from 'vue';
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
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Item,
    ItemActions,
    ItemContent,
    ItemDescription,
    ItemGroup,
    ItemMedia,
    ItemSeparator,
    ItemTitle,
} from '@/components/ui/item';
import { Spinner } from '@/components/ui/spinner';
import { safeExternalUrl } from '@/lib/url';
import type { PatreonAccount, ProfileUser, SteamAccount } from '@/types';

const props = defineProps<{
    user: ProfileUser;
    steam: SteamAccount | null;
    patreon: PatreonAccount | null;
}>();

const unlinkingSteam = ref(false);
const unlinkingPatreon = ref(false);

const steamProfileHref = computed(() => safeExternalUrl(props.steam?.profileUrl));
const patreonHref = computed(() => safeExternalUrl(props.patreon?.url));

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
</script>

<template>
    <Card>
        <CardHeader>
            <CardTitle>Connected Accounts</CardTitle>
            <CardDescription>Manage the external identities tied to your Sublist account.</CardDescription>
        </CardHeader>

        <CardContent class="flex flex-col gap-4">
            <ItemGroup>
                <Item class="px-0">
                    <ItemMedia variant="icon" class="text-primary">
                        <TwitchIcon />
                    </ItemMedia>
                    <ItemContent>
                        <ItemTitle>
                            <span>Twitch</span>
                            <Badge variant="success">Connected</Badge>
                        </ItemTitle>
                        <ItemDescription class="flex flex-wrap items-center gap-2 text-xs">
                            <span>@{{ user.name }}</span>
                            <span>-</span>
                            <span>ID <span class="font-mono">{{ user.uid }}</span></span>
                        </ItemDescription>
                    </ItemContent>
                    <ItemActions v-if="user.channelTokenInvalid">
                        <Button as-child variant="destructive" size="sm">
                            <a href="/auth/twitch/redirect">Reconnect</a>
                        </Button>
                    </ItemActions>
                </Item>

                <ItemSeparator />

                <Item class="px-0">
                    <ItemMedia variant="icon">
                        <SteamIcon />
                    </ItemMedia>
                    <ItemContent>
                        <ItemTitle>
                            <span>Steam</span>
                            <Badge :variant="steam ? 'success' : 'secondary'">
                                {{ steam ? 'Linked' : 'Not linked' }}
                            </Badge>
                        </ItemTitle>
                        <ItemDescription v-if="steam" class="flex flex-wrap items-center gap-2 text-xs">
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
                        </ItemDescription>
                        <ItemDescription v-else class="text-xs">
                            Link Steam to include your SteamID64 on supported server allowlists.
                        </ItemDescription>
                    </ItemContent>
                    <ItemActions>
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
                                        Your SteamID64 (<span class="font-mono text-foreground">{{
                                            steam.steamId
                                        }}</span
                                        >) will be removed from Sublist and affected allowlists will be refreshed.
                                    </AlertDialogDescription>
                                </AlertDialogHeader>
                                <AlertDialogFooter>
                                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                                    <AlertDialogAction variant="destructive" @click="unlinkSteam">
                                        Unlink Steam
                                    </AlertDialogAction>
                                </AlertDialogFooter>
                            </AlertDialogContent>
                        </AlertDialog>
                    </ItemActions>
                </Item>

                <template v-if="user.isBroadcaster">
                    <ItemSeparator />

                    <Item class="px-0">
                        <ItemMedia variant="icon">
                            <PatreonIcon />
                        </ItemMedia>
                        <ItemContent>
                            <ItemTitle>
                                <span>Patreon</span>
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
                            </ItemTitle>
                            <ItemDescription v-if="patreon" class="flex flex-wrap items-center gap-2 text-xs">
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
                            </ItemDescription>
                            <ItemDescription v-else class="text-xs">
                                Connect Patreon to serve supporter allowlists alongside Twitch.
                            </ItemDescription>
                        </ItemContent>
                        <ItemActions>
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
                                            <AlertDialogAction variant="destructive" @click="unlinkPatreon">
                                                Unlink Patreon
                                            </AlertDialogAction>
                                        </AlertDialogFooter>
                                    </AlertDialogContent>
                                </AlertDialog>
                            </template>
                        </ItemActions>
                    </Item>
                </template>
            </ItemGroup>

            <Alert v-if="user.isBroadcaster && patreon && patreon.needsCampaign" variant="warning">
                <AlertTriangleIcon />
                <AlertTitle>Select a Patreon campaign</AlertTitle>
                <AlertDescription>
                    Choose which campaign Sublist should read supporters from to activate your Patreon endpoints.
                </AlertDescription>
            </Alert>
        </CardContent>
    </Card>
</template>
