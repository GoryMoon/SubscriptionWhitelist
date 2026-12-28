<script setup lang="ts">
import { Link, router, useForm, usePage } from '@inertiajs/vue3';
import { AlertCircleIcon, CheckCircle2Icon, RefreshCwIcon } from '@lucide/vue';
import { computed, ref } from 'vue';
import TwitchHandleLink from '@/components/TwitchHandleLink.vue';
import UserAvatar from '@/components/UserAvatar.vue';
import SteamIcon from '@/components/icons/SteamIcon.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Field,
    FieldContent,
    FieldDescription,
    FieldError,
    FieldGroup,
    FieldLabel,
    FieldSeparator,
} from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/AppLayout.vue';
import type {
    AppPageProps,
    ChannelInviteChannel,
    ChannelInviteExistingEntry,
    ChannelInviteStatus,
    SteamAccount,
} from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    inviteStatus: ChannelInviteStatus;
    requestedName: string;
    channel: ChannelInviteChannel | null;
    signInUrl: string | null;
    existingEntry: ChannelInviteExistingEntry | null;
    steam: SteamAccount | null;
    checkError: string | null;
}>();

const page = usePage<AppPageProps>();
const isAuthenticated = computed(() => Boolean(page.props.auth.user));

const form = useForm({
    username: '',
    attachSteam: false,
});
const joiningWithSteam = ref(false);
const rechecking = ref(false);

const channelPath = computed(() => `/channel/${encodeURIComponent(props.channel?.name ?? props.requestedName)}`);

const tierLabels = computed(() => {
    const plans = props.channel?.allowedPlans ?? ['1000', '2000', '3000'];
    const labels: string[] = [];
    if (plans.includes('1000')) labels.push('Tier 1 / Prime');
    if (plans.includes('2000')) labels.push('Tier 2');
    if (plans.includes('3000')) labels.push('Tier 3');
    return labels.join(', ');
});

function submitUsername(): void {
    form.post(channelPath.value, { preserveScroll: true });
}

function joinWithSteam(): void {
    if (!props.steam || joiningWithSteam.value) {
        return;
    }
    joiningWithSteam.value = true;
    router.post(
        channelPath.value,
        { useSteam: true, attachSteam: true },
        {
            preserveScroll: true,
            onFinish: () => {
                joiningWithSteam.value = false;
            },
        },
    );
}

function recheck(): void {
    rechecking.value = true;
    router.reload({
        onFinish: () => {
            rechecking.value = false;
        },
    });
}
</script>

<template>
    <div class="flex flex-1 items-center justify-center py-8">
        <Card class="w-full max-w-md">
            <template v-if="inviteStatus === 'not_found' || !channel">
                <CardHeader class="justify-items-center gap-2 text-center">
                    <CardTitle class="text-xl">Channel not found</CardTitle>
                    <CardDescription>
                        We couldn&rsquo;t find an active Sublist allowlist for
                        <span class="font-mono text-foreground">@{{ requestedName }}</span>.
                    </CardDescription>
                </CardHeader>
                <CardFooter class="justify-center">
                    <Button as-child variant="outline">
                        <Link :href="isAuthenticated ? '/subscriber' : '/'">
                            {{ isAuthenticated ? 'Back to My Allowlists' : 'Back to Home' }}
                        </Link>
                    </Button>
                </CardFooter>
            </template>

            <template v-else>
                <CardHeader class="justify-items-center gap-3 text-center">
                    <UserAvatar size="lg" :src="channel.avatarUrl" :name="channel.displayName" />
                    <div class="flex flex-col gap-1">
                        <CardTitle class="text-xl">{{ channel.displayName }}</CardTitle>
                        <TwitchHandleLink
                            :name="channel.name"
                            show-icon
                            class="justify-center text-xs text-muted-foreground"
                        />
                    </div>
                </CardHeader>

                <CardContent class="flex flex-col gap-4">
                    <template v-if="inviteStatus === 'disabled'">
                        <Alert>
                            <AlertCircleIcon />
                            <AlertTitle>Allowlist paused</AlertTitle>
                            <AlertDescription>
                                {{ channel.displayName }}&rsquo;s allowlist is currently disabled. Check back later.
                            </AlertDescription>
                        </Alert>
                    </template>

                    <template v-else-if="inviteStatus === 'guest'">
                        <p class="text-center text-sm text-muted-foreground">
                            Sign in with Twitch to verify your subscription to
                            <strong class="text-foreground">{{ channel.displayName }}</strong> and add your game
                            username to their allowlist.
                        </p>
                        <p v-if="tierLabels" class="text-center text-xs text-muted-foreground">
                            Accepted tiers: <span class="text-foreground">{{ tierLabels }}</span>
                        </p>
                        <Button as-child size="lg" class="w-full">
                            <a :href="signInUrl || `/auth/twitch/redirect?intended=${encodeURIComponent(channelPath)}`">
                                <TwitchIcon data-icon="inline-start" />
                                Sign in with Twitch to join
                            </a>
                        </Button>
                    </template>

                    <template v-else-if="inviteStatus === 'already_listed' && existingEntry">
                        <Alert>
                            <CheckCircle2Icon />
                            <AlertTitle>You&rsquo;re already listed</AlertTitle>
                            <AlertDescription>
                                You have an entry on {{ channel.displayName }}&rsquo;s allowlist as
                                <span class="font-mono font-medium text-foreground">{{ existingEntry.username }}</span>.
                            </AlertDescription>
                        </Alert>
                        <div class="flex flex-wrap justify-center gap-2">
                            <Badge :variant="existingEntry.valid ? 'success' : 'destructive'">
                                {{ existingEntry.valid ? 'Subscribed' : 'Expired' }}
                            </Badge>
                            <Badge v-if="existingEntry.minecraftUsername" variant="success">
                                MC: {{ existingEntry.minecraftUsername }}
                            </Badge>
                            <Badge v-if="existingEntry.steamLinked" variant="success">Steam Linked</Badge>
                        </div>
                    </template>

                    <template v-else-if="inviteStatus === 'not_subscribed'">
                        <Alert variant="destructive">
                            <AlertCircleIcon />
                            <AlertTitle>{{ checkError ? 'Verification error' : 'Subscription required' }}</AlertTitle>
                            <AlertDescription>
                                {{
                                    checkError ||
                                    `You need an active Twitch subscription (${tierLabels}) to ${channel.displayName} to join this allowlist.`
                                }}
                            </AlertDescription>
                        </Alert>
                        <div class="flex flex-col gap-2 sm:flex-row">
                            <Button as-child variant="default" class="flex-1">
                                <a
                                    :href="`https://twitch.tv/${encodeURIComponent(channel.name)}`"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                >
                                    <TwitchIcon data-icon="inline-start" />
                                    Subscribe on Twitch
                                </a>
                            </Button>
                            <Button variant="outline" :disabled="rechecking" @click="recheck">
                                <Spinner v-if="rechecking" data-icon="inline-start" />
                                <RefreshCwIcon v-else data-icon="inline-start" />
                                Re-check
                            </Button>
                        </div>
                    </template>

                    <template v-else-if="inviteStatus === 'eligible'">
                        <p class="text-center text-sm text-muted-foreground">
                            Your subscription is verified. Enter your game username to join
                            <strong class="text-foreground">{{ channel.displayName }}</strong>&rsquo;s allowlist.
                        </p>

                        <form class="flex flex-col gap-4" @submit.prevent="submitUsername">
                            <FieldGroup>
                                <Field :data-invalid="Boolean(form.errors.username) || undefined">
                                    <FieldLabel for="invite-username">Game username</FieldLabel>
                                    <Input
                                        id="invite-username"
                                        v-model="form.username"
                                        placeholder="e.g. Notch"
                                        class="font-mono"
                                        :aria-invalid="Boolean(form.errors.username) || undefined"
                                        required
                                    />
                                    <FieldDescription>
                                        Minecraft usernames are verified automatically with Mojang after joining.
                                    </FieldDescription>
                                    <FieldError v-if="form.errors.username">{{ form.errors.username }}</FieldError>
                                </Field>

                                <Field v-if="steam" orientation="horizontal">
                                    <Checkbox id="attach-steam" v-model="form.attachSteam" />
                                    <FieldContent>
                                        <FieldLabel for="attach-steam">Also link my Steam account</FieldLabel>
                                        <FieldDescription>{{ steam.name }} ({{ steam.steamId }})</FieldDescription>
                                    </FieldContent>
                                </Field>
                            </FieldGroup>

                            <Button
                                type="submit"
                                size="lg"
                                class="w-full"
                                :disabled="form.processing || joiningWithSteam"
                            >
                                <Spinner v-if="form.processing" data-icon="inline-start" />
                                {{ form.processing ? 'Joining...' : 'Join Allowlist' }}
                            </Button>
                        </form>

                        <template v-if="steam">
                            <FieldSeparator class="text-xs **:data-[slot=field-separator-content]:bg-card">
                                or
                            </FieldSeparator>
                            <Button
                                variant="outline"
                                class="w-full"
                                :disabled="joiningWithSteam || form.processing"
                                @click="joinWithSteam"
                            >
                                <Spinner v-if="joiningWithSteam" data-icon="inline-start" />
                                <SteamIcon v-else data-icon="inline-start" />
                                Join with Steam ({{ steam.name }})
                            </Button>
                        </template>
                        <div v-else class="text-center text-xs text-muted-foreground">
                            Playing a Steam game?
                            <a
                                :href="`/auth/steam/link?return=${encodeURIComponent(channelPath)}`"
                                class="font-medium text-foreground underline underline-offset-4 hover:text-primary"
                            >
                                Link Steam
                            </a>
                            to join with one click.
                        </div>
                    </template>
                </CardContent>

                <CardFooter
                    v-if="inviteStatus === 'already_listed' || inviteStatus === 'disabled'"
                    class="justify-center"
                >
                    <Button as-child variant="outline">
                        <Link :href="isAuthenticated ? '/subscriber' : '/'">
                            {{ isAuthenticated ? 'Manage on My Allowlists' : 'Back to Home' }}
                        </Link>
                    </Button>
                </CardFooter>
            </template>
        </Card>
    </div>
</template>
