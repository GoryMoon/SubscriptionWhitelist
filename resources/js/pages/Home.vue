<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { ArrowRightIcon, CheckIcon, Code2Icon, RadioIcon, RefreshCwIcon, ShieldCheckIcon, StarIcon } from '@lucide/vue';
import { computed } from 'vue';
import MinecraftIcon from '@/components/icons/MinecraftIcon.vue';
import PatreonIcon from '@/components/icons/PatreonIcon.vue';
import SteamIcon from '@/components/icons/SteamIcon.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AppPageProps, HomeStats } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    stats: HomeStats;
}>();

const numberFormatter = new Intl.NumberFormat();

const statItems = computed(() => [
    { label: 'Active channels', value: numberFormatter.format(props.stats.activeChannels) },
    { label: 'Active entries', value: numberFormatter.format(props.stats.activeEntries) },
    { label: 'API requests served', value: numberFormatter.format(props.stats.totalRequests) },
]);

const page = usePage<AppPageProps>();
const user = computed(() => page.props.auth.user);

const features = [
    {
        title: 'Twitch Tier Sync',
        description:
            'Filter allowlists by Tier 1, Tier 2, or Tier 3 subscriptions on a daily, twice-weekly, or weekly schedule, with an optional Prime grace period.',
        icon: RefreshCwIcon,
    },
    {
        title: 'Multi-Format API',
        description:
            'Serve deterministic lists as JSON arrays, newline-separated text, CSV, or native Minecraft allowlist JSON.',
        icon: Code2Icon,
    },
    {
        title: 'Minecraft UUID Verification',
        description:
            'Usernames are verified against Mojang with UUIDs kept automatically up to date when players rename their accounts.',
        icon: MinecraftIcon,
    },
    {
        title: 'SteamID64 Support',
        description:
            'Subscribers can link their Steam account to expose verified SteamID64 allowlists for dedicated game servers.',
        icon: SteamIcon,
    },
    {
        title: 'Patreon Filtering',
        description:
            'Combine Twitch with Patreon campaigns using query filters for tiers, paid status, pledge minimums, and lifetime support totals.',
        icon: PatreonIcon,
    },
    {
        title: 'Open Source & Privacy-First',
        description:
            'Only essential session cookies and encrypted OAuth tokens are stored. Delete your account anytime to wipe every linked entry.',
        icon: ShieldCheckIcon,
    },
];

const steps = [
    {
        number: '01',
        title: 'Connect with Twitch',
        description:
            'Broadcasters and subscribers sign in with Twitch to verify channel roles and active subscriptions.',
    },
    {
        number: '02',
        title: 'Configure & Link Accounts',
        description:
            'Pick eligible tiers, sync cadence, and optional Steam or Patreon links. Subscribers submit their game usernames once.',
    },
    {
        number: '03',
        title: 'Point Your Server at the API',
        description:
            'Copy your channel endpoint URL into your Minecraft, Steam, or custom automation script for reliable allowlist updates.',
    },
];

const sampleFormats = [
    {
        value: 'newline',
        label: 'Newline',
        endpoint: 'GET /api/xK9mP2qR/nl',
        contentType: 'text/plain',
        payload: `Notch
jeb_
Dinnerbone`,
    },
    {
        value: 'csv',
        label: 'CSV',
        endpoint: 'GET /api/xK9mP2qR/csv',
        contentType: 'text/csv',
        payload: `Notch,jeb_,Dinnerbone`,
    },
    {
        value: 'json',
        label: 'JSON',
        endpoint: 'GET /api/xK9mP2qR/json',
        contentType: 'application/json',
        payload: `["Notch", "jeb_", "Dinnerbone"]`,
    },
    {
        value: 'allowlist',
        label: 'Minecraft allowlist',
        endpoint: 'GET /api/xK9mP2qR/minecraft/allowlist',
        contentType: 'application/json',
        payload: `[
    {
        "uuid": "069a79f4-44e9-4726-a5be-fca90e38aaf5",
        "name": "Notch"
    },
    {
        "uuid": "853c80ef-3c37-49fd-aa49-938b674adae6",
        "name": "jeb_"
    },
    {
        "uuid": "61699b2e-d327-4a01-9f1e-0ea8c3f06bc6",
        "name": "Dinnerbone"
    }
]`,
    },
    {
        value: 'steam',
        label: 'SteamID64',
        endpoint: 'GET /api/xK9mP2qR/steam/nl',
        contentType: 'text/plain',
        payload: `76561197960287930
76561197960435530`,
    },
    {
        value: 'patreon',
        label: 'Patreon',
        endpoint: 'GET /api/xK9mP2qR/patreon/json?py=1&min=500',
        contentType: 'application/json',
        payload: `["Alex Mercer", "Sam Taylor"]`,
    },
];

const platforms = [
    { name: 'Twitch', icon: TwitchIcon },
    { name: 'Minecraft', icon: MinecraftIcon },
    { name: 'Steam', icon: SteamIcon },
    { name: 'Patreon', icon: PatreonIcon },
];

const broadcasterPerks = [
    'Filter eligible Twitch tiers (Tier 1, Tier 2, Tier 3) with optional Prime grace period',
    'Schedule automatic background syncs daily, twice weekly, or weekly',
    'Add custom usernames that stay allowlisted regardless of subscription status',
    'Import and export entries via CSV, and inspect endpoint traffic stats',
    'Optionally connect Patreon with query filters for paid status, tiers, and minimums',
];

const subscriberPerks = [
    'Sign in once with Twitch - no extra passwords or accounts to create',
    'Submit or update your Minecraft username directly on any streamer’s invite page',
    'Optionally link Steam once to include your SteamID64 across supported channels',
    'Keep access automatically when you rename your Minecraft account',
    'Remove individual entries or delete your account completely anytime',
];

const faqs = [
    {
        question: 'What happens when a subscription expires?',
        answer: 'On the next scheduled sync (or manual sync), expired subscribers are marked invalid and removed from public allowlist endpoints. Broadcasters can enable a Prime grace period to avoid brief lapses.',
    },
    {
        question: 'Does it handle Minecraft name changes?',
        answer: 'Yes. Verified usernames are linked to Mojang UUIDs and refreshed periodically so renamed players stay allowlisted under their current name.',
    },
    {
        question: 'Do I need a server plugin or mod?',
        answer: 'No custom plugin is required. Any server host, mod, cron job, or script that can fetch a plain HTTP URL can pull JSON, CSV, newline, or Minecraft allowlist output directly.',
    },
    {
        question: 'Is Sublist free to use?',
        answer: 'Yes. Sublist is free and open source. Hosting costs are covered personally with optional support via PayPal or Patreon on the About page.',
    },
];
</script>

<template>
    <div class="flex flex-col gap-16 py-6 sm:py-10">
        <section class="mx-auto flex max-w-3xl flex-col items-center gap-6 py-4 text-center sm:py-8">
            <div class="flex flex-col gap-4">
                <h1 class="text-4xl font-bold tracking-tight text-foreground sm:text-5xl">
                    Keep your subscriber allowlist effortlessly in sync.
                </h1>
                <p class="mx-auto max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
                    Sublist connects Twitch subscriptions and Patreon campaigns to your Minecraft, Steam, and custom
                    game servers through fast, reliable HTTP endpoints.
                </p>
            </div>

            <div class="flex flex-wrap items-center justify-center gap-3">
                <Button v-if="user" as-child size="lg">
                    <Link href="/dashboard">
                        Go to Dashboard
                        <ArrowRightIcon data-icon="inline-end" />
                    </Link>
                </Button>
                <Button v-else as-child size="lg">
                    <Link href="/login">
                        <TwitchIcon data-icon="inline-start" />
                        Sign in with Twitch
                    </Link>
                </Button>
                <Button as-child size="lg" variant="outline">
                    <Link href="/about">Learn more</Link>
                </Button>
            </div>

            <div class="flex flex-wrap items-center justify-center gap-x-6 gap-y-2 pt-2 text-sm text-muted-foreground">
                <div v-for="platform in platforms" :key="platform.name" class="flex items-center gap-1.5">
                    <component :is="platform.icon" class="size-4" />
                    <span>{{ platform.name }}</span>
                </div>
            </div>
        </section>

        <section class="grid gap-4 sm:grid-cols-3" aria-label="Platform statistics">
            <Card v-for="item in statItems" :key="item.label">
                <CardHeader class="gap-1 text-center">
                    <CardDescription>{{ item.label }}</CardDescription>
                    <CardTitle class="text-3xl font-bold tracking-tight tabular-nums">{{ item.value }}</CardTitle>
                </CardHeader>
            </Card>
        </section>

        <Separator />

        <section class="flex flex-col gap-8">
            <div class="flex flex-col gap-2">
                <h2 class="text-2xl font-semibold tracking-tight sm:text-3xl">Built for streamers and communities</h2>
                <p class="max-w-2xl text-sm text-muted-foreground sm:text-base">
                    Everything you need to keep game server access aligned with active supporters without manual
                    spreadsheets.
                </p>
            </div>

            <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Card v-for="feature in features" :key="feature.title">
                    <CardHeader class="gap-3">
                        <div
                            class="flex size-9 items-center justify-center rounded-md border border-border bg-muted text-primary"
                        >
                            <component :is="feature.icon" class="size-4" />
                        </div>
                        <CardTitle>{{ feature.title }}</CardTitle>
                        <CardDescription class="leading-relaxed">{{ feature.description }}</CardDescription>
                    </CardHeader>
                </Card>
            </div>
        </section>

        <Separator />

        <section class="flex flex-col gap-8">
            <div class="flex flex-col gap-2">
                <h2 class="text-2xl font-semibold tracking-tight sm:text-3xl">Output formats</h2>
                <p class="max-w-2xl text-sm text-muted-foreground sm:text-base">
                    Choose the exact endpoint format your game server, mod, or sync script expects.
                </p>
            </div>

            <Tabs default-value="newline" class="flex flex-col gap-4">
                <TabsList class="flex h-auto w-full flex-wrap justify-start gap-1">
                    <TabsTrigger v-for="format in sampleFormats" :key="format.value" :value="format.value">
                        {{ format.label }}
                    </TabsTrigger>
                </TabsList>

                <TabsContent v-for="format in sampleFormats" :key="format.value" :value="format.value">
                    <Card class="overflow-hidden">
                        <CardHeader class="border-b border-border bg-muted/40 py-3">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <span class="truncate font-mono text-xs text-muted-foreground">
                                    {{ format.endpoint }}
                                </span>
                                <div class="flex items-center gap-2">
                                    <Badge variant="outline" class="font-mono">{{ format.contentType }}</Badge>
                                    <Badge variant="success">200 OK</Badge>
                                </div>
                            </div>
                        </CardHeader>
                        <CardContent class="p-4 sm:p-5">
                            <pre
                                class="overflow-x-auto font-mono text-xs leading-relaxed text-foreground sm:text-sm"
                            ><code>{{ format.payload }}</code></pre>
                        </CardContent>
                    </Card>
                </TabsContent>
            </Tabs>

            <p class="text-xs leading-relaxed text-muted-foreground">
                Showing 6 of 17 supported endpoint variants - including Minecraft UUID/Twitch combinations, Steam
                CSV/JSON, and Patreon CSV/Newline. Full copyable URLs are available on your channel’s Links page once
                set up.
            </p>
        </section>

        <Separator />

        <section class="flex flex-col gap-8">
            <div class="flex flex-col gap-2">
                <h2 class="text-2xl font-semibold tracking-tight sm:text-3xl">How it works</h2>
                <p class="max-w-2xl text-sm text-muted-foreground sm:text-base">
                    Set up an allowlist once and let scheduled background syncs handle the rest.
                </p>
            </div>

            <div class="grid gap-4 md:grid-cols-3">
                <Card v-for="step in steps" :key="step.number">
                    <CardHeader class="gap-2">
                        <span class="font-mono text-xs font-semibold text-primary">Step {{ step.number }}</span>
                        <CardTitle>{{ step.title }}</CardTitle>
                        <CardDescription class="leading-relaxed">{{ step.description }}</CardDescription>
                    </CardHeader>
                </Card>
            </div>
        </section>

        <Separator />

        <section class="grid gap-4 md:grid-cols-2">
            <Card>
                <CardHeader class="gap-2">
                    <div class="flex items-center gap-2">
                        <RadioIcon class="size-4 text-primary" />
                        <CardTitle>For Broadcasters</CardTitle>
                    </div>
                    <CardDescription>Full control over tiers, sync schedules, and server endpoints.</CardDescription>
                </CardHeader>
                <CardContent>
                    <ul class="flex flex-col gap-2.5 text-sm text-muted-foreground">
                        <li v-for="item in broadcasterPerks" :key="item" class="flex items-start gap-2">
                            <CheckIcon class="mt-0.5 size-4 shrink-0 text-primary" />
                            <span>{{ item }}</span>
                        </li>
                    </ul>
                </CardContent>
            </Card>

            <Card>
                <CardHeader class="gap-2">
                    <div class="flex items-center gap-2">
                        <StarIcon class="size-4 text-primary" />
                        <CardTitle>For Subscribers</CardTitle>
                    </div>
                    <CardDescription>Join your favorite creator’s server in under a minute.</CardDescription>
                </CardHeader>
                <CardContent>
                    <ul class="flex flex-col gap-2.5 text-sm text-muted-foreground">
                        <li v-for="item in subscriberPerks" :key="item" class="flex items-start gap-2">
                            <CheckIcon class="mt-0.5 size-4 shrink-0 text-primary" />
                            <span>{{ item }}</span>
                        </li>
                    </ul>
                </CardContent>
            </Card>
        </section>

        <Separator />

        <section class="flex flex-col gap-8">
            <div class="flex flex-col gap-2">
                <h2 class="text-2xl font-semibold tracking-tight sm:text-3xl">Frequently asked questions</h2>
                <p class="max-w-2xl text-sm text-muted-foreground sm:text-base">
                    Quick answers about syncing, game accounts, and server integration.
                </p>
            </div>

            <div class="grid gap-4 md:grid-cols-2">
                <Card v-for="faq in faqs" :key="faq.question">
                    <CardHeader class="gap-2">
                        <CardTitle class="text-base">{{ faq.question }}</CardTitle>
                        <CardDescription class="leading-relaxed">{{ faq.answer }}</CardDescription>
                    </CardHeader>
                </Card>
            </div>
        </section>

        <Card>
            <CardHeader class="justify-items-center gap-3 text-center">
                <CardTitle class="text-2xl">Ready to automate your allowlist?</CardTitle>
                <CardDescription class="max-w-lg">
                    Sign in with Twitch to configure your channel or link your game usernames in seconds.
                </CardDescription>
            </CardHeader>
            <CardContent class="flex flex-wrap items-center justify-center gap-3">
                <Button v-if="user" as-child size="lg">
                    <Link href="/dashboard">
                        Go to Dashboard
                        <ArrowRightIcon data-icon="inline-end" />
                    </Link>
                </Button>
                <Button v-else as-child size="lg">
                    <Link href="/login">
                        <TwitchIcon data-icon="inline-start" />
                        Sign in with Twitch
                    </Link>
                </Button>
                <Button as-child size="lg" variant="outline">
                    <Link href="/about">About Sublist</Link>
                </Button>
            </CardContent>
        </Card>
    </div>
</template>
