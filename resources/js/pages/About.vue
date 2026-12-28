<script setup lang="ts">
import { ExternalLinkIcon, HeartIcon } from '@lucide/vue';
import { computed } from 'vue';
import GitHubIcon from '@/components/icons/GitHubIcon.vue';
import PatreonIcon from '@/components/icons/PatreonIcon.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Item, ItemContent, ItemDescription, ItemTitle } from '@/components/ui/item';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/AppLayout.vue';
import type { BuildInfo } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    buildInfo: BuildInfo;
}>();

const hasCommitLink = computed(() => /^[0-9a-f]{7,40}$/i.test(props.buildInfo.commit));
const commitUrl = computed(() => `https://github.com/GoryMoon/SubscriptionWhitelist/commit/${props.buildInfo.commit}`);

const formattedBuildTime = computed(() => {
    const raw = props.buildInfo.buildTime;
    if (!raw || raw === 'unknown') {
        return 'unknown';
    }
    const parsed = new Date(raw);
    if (Number.isNaN(parsed.getTime())) {
        return raw;
    }
    return parsed.toUTCString();
});

const stackGroups = [
    {
        category: 'Backend & Infrastructure',
        items: [
            { name: 'Go', url: 'https://go.dev', description: 'Compiled, low-memory runtime and standard library' },
            {
                name: 'Laravel for Go',
                url: 'https://laravel.com/go',
                description: 'Routing, ORM, queues, scheduler, Inertia, and Reverb WebSockets',
            },
            {
                name: 'PostgreSQL',
                url: 'https://www.postgresql.org',
                description: 'Primary relational store for channels, users, entries, and stats rollups',
            },
            {
                name: 'Redis / Valkey',
                url: 'https://valkey.io',
                description: 'Public list caching, rate limiting, and priority background queues',
            },
            { name: 'Sqids', url: 'https://sqids.org', description: 'Short, URL-safe public channel and user IDs' },
        ],
    },
    {
        category: 'Frontend',
        items: [
            {
                name: 'Vue 3 & TypeScript',
                url: 'https://vuejs.org',
                description: 'Composition API with strict static type checking',
            },
            {
                name: 'Inertia v3',
                url: 'https://inertiajs.com',
                description: 'SPA navigation driven by server-side Go handlers',
            },
            {
                name: 'Tailwind CSS v4',
                url: 'https://tailwindcss.com',
                description: 'CSS-variable semantic theming with light and dark modes',
            },
            {
                name: 'shadcn-vue & Reka UI',
                url: 'https://www.shadcn-vue.com',
                description: 'Accessible UI primitives with crisp neutral surfaces',
            },
            {
                name: 'Laravel Echo',
                url: 'https://github.com/laravel/echo',
                description: 'Realtime WebSocket subscriptions powered by Go Reverb',
            },
            {
                name: 'Lucide',
                url: 'https://lucide.dev',
                description: 'Clean, consistent SVG iconography',
            },
        ],
    },
    {
        category: 'Integrations',
        items: [
            {
                name: 'Twitch Helix API',
                url: 'https://dev.twitch.tv/docs/api/',
                description: 'OAuth2 login and batched subscriber verification',
            },
            {
                name: 'Mojang API',
                url: 'https://minecraft.wiki/w/Mojang_API',
                description: 'Username verification, chunked lookups, and UUID normalization',
            },
            {
                name: 'Steam',
                url: 'https://partner.steamgames.com/doc/webapi',
                description: 'Account linking and SteamID64 profile summaries',
            },
            {
                name: 'Patreon API v2',
                url: 'https://docs.patreon.com',
                description: 'Campaign selection, published tiers, and member filtering',
            },
        ],
    },
];
</script>

<template>
    <div class="flex flex-col gap-6">
        <div class="flex flex-col gap-1">
            <h1 class="text-3xl font-bold tracking-tight">About Sublist</h1>
            <p class="text-muted-foreground">
                Formerly Subscription Whitelist - rebuilt in Go and Vue 3 for speed, reliability, and clarity.
            </p>
        </div>

        <div class="grid gap-6 lg:grid-cols-3">
            <Card class="lg:col-span-2">
                <CardHeader>
                    <CardTitle>Project &amp; Creator</CardTitle>
                    <CardDescription>Open-source hobby project maintained by @Gory_Moon</CardDescription>
                </CardHeader>
                <CardContent class="flex flex-col gap-4 text-sm leading-relaxed text-muted-foreground">
                    <p>
                        Sublist started as a replacement for an earlier Twitch whitelist tool and continues to evolve as
                        an open-source project. If you run into a bug or want to request a feature, open an issue on
                        GitHub.
                    </p>
                    <p>
                        Hosting and maintenance are completely free to use. If you find Sublist useful and would like to
                        support ongoing server costs, donations are appreciated via PayPal or Patreon.
                    </p>

                    <Separator />

                    <div class="flex flex-wrap items-center gap-2">
                        <Button as-child variant="outline" size="sm">
                            <a
                                href="https://github.com/GoryMoon/SubscriptionWhitelist"
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                <GitHubIcon data-icon="inline-start" />
                                GitHub
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                        <Button as-child variant="outline" size="sm">
                            <a
                                href="https://github.com/GoryMoon/SubscriptionWhitelist/issues"
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                Issues
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                        <Button as-child variant="outline" size="sm">
                            <a
                                href="https://github.com/GoryMoon/SubscriptionWhitelist/releases"
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                Releases
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                        <Button as-child variant="outline" size="sm">
                            <a href="https://x.com/Gory_moon" target="_blank" rel="noopener noreferrer">
                                X (@Gory_moon)
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                        <Button as-child variant="outline" size="sm">
                            <a href="https://paypal.me/GustafJ" target="_blank" rel="noopener noreferrer">
                                <HeartIcon data-icon="inline-start" />
                                PayPal
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                        <Button as-child variant="outline" size="sm">
                            <a href="https://www.patreon.com/GoryMoon" target="_blank" rel="noopener noreferrer">
                                <PatreonIcon data-icon="inline-start" />
                                Patreon
                                <ExternalLinkIcon data-icon="inline-end" />
                            </a>
                        </Button>
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Build &amp; Runtime</CardTitle>
                    <CardDescription>Current server version metadata</CardDescription>
                </CardHeader>
                <CardContent>
                    <dl class="flex flex-col gap-3 text-sm">
                        <div class="flex items-center justify-between gap-2">
                            <dt class="text-muted-foreground">Version</dt>
                            <dd class="font-mono font-medium">{{ buildInfo.version }}</dd>
                        </div>
                        <Separator />
                        <div class="flex items-center justify-between gap-2">
                            <dt class="text-muted-foreground">Commit</dt>
                            <dd class="flex items-center gap-1.5 font-mono">
                                <a
                                    v-if="hasCommitLink"
                                    :href="commitUrl"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    class="text-primary underline-offset-4 hover:underline"
                                >
                                    {{ buildInfo.shortCommit }}
                                </a>
                                <span v-else>{{ buildInfo.shortCommit }}</span>
                                <Badge v-if="buildInfo.modified" variant="warning">dirty</Badge>
                            </dd>
                        </div>
                        <Separator />
                        <div class="flex items-center justify-between gap-2">
                            <dt class="text-muted-foreground">Go</dt>
                            <dd class="font-mono text-xs">{{ buildInfo.goVersion }}</dd>
                        </div>
                        <Separator />
                        <div class="flex items-center justify-between gap-2">
                            <dt class="text-muted-foreground">Laravel Go</dt>
                            <dd class="font-mono text-xs">v{{ buildInfo.laravelVersion }}</dd>
                        </div>
                        <Separator />
                        <div class="flex flex-col gap-1">
                            <dt class="text-muted-foreground">Built</dt>
                            <dd class="font-mono text-xs text-muted-foreground">{{ formattedBuildTime }}</dd>
                        </div>
                    </dl>
                </CardContent>
            </Card>
        </div>

        <Card>
            <CardHeader>
                <CardTitle>Public API &amp; Status</CardTitle>
                <CardDescription>Operational details for game servers and automation scripts</CardDescription>
            </CardHeader>
            <CardContent class="grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
                <Item variant="muted" class="flex-col items-start">
                    <ItemContent>
                        <ItemTitle>Access</ItemTitle>
                        <ItemDescription class="line-clamp-none text-xs leading-relaxed">
                            Read-only public endpoints with no API key required and CORS enabled.
                        </ItemDescription>
                    </ItemContent>
                </Item>
                <Item variant="muted" class="flex-col items-start">
                    <ItemContent>
                        <ItemTitle>Rate limit</ItemTitle>
                        <ItemDescription class="line-clamp-none text-xs leading-relaxed">
                            <span class="font-mono text-foreground">60 req/min/IP</span> per public list bucket.
                        </ItemDescription>
                    </ItemContent>
                </Item>
                <Item variant="muted" class="flex-col items-start">
                    <ItemContent>
                        <ItemTitle>Caching</ItemTitle>
                        <ItemDescription class="line-clamp-none text-xs leading-relaxed">
                            30 min standard / 5 min Patreon, automatically invalidated on list updates.
                        </ItemDescription>
                    </ItemContent>
                </Item>
                <Item variant="muted" class="flex-col items-start">
                    <ItemContent class="h-full">
                        <ItemTitle>Service health</ItemTitle>
                        <ItemDescription class="line-clamp-none text-xs leading-relaxed">
                            Live readiness status for the app, database, and cache.
                        </ItemDescription>
                        <a
                            href="/health"
                            target="_blank"
                            rel="noopener noreferrer"
                            class="mt-auto inline-flex w-fit items-center gap-1 pt-1 text-xs font-medium text-primary underline-offset-4 hover:underline"
                        >
                            <span>Check /health</span>
                            <ExternalLinkIcon class="size-3" />
                        </a>
                    </ItemContent>
                </Item>
            </CardContent>
        </Card>

        <Card>
            <CardHeader>
                <CardTitle>v2 Technology Stack</CardTitle>
                <CardDescription>Key frameworks and services powering Sublist</CardDescription>
            </CardHeader>
            <CardContent class="grid gap-6 md:grid-cols-3">
                <div v-for="group in stackGroups" :key="group.category" class="flex flex-col gap-3">
                    <h3 class="text-sm font-semibold text-foreground">{{ group.category }}</h3>
                    <ul class="flex flex-col gap-3">
                        <li v-for="item in group.items" :key="item.name" class="flex flex-col gap-0.5 text-sm">
                            <a
                                :href="item.url"
                                target="_blank"
                                rel="noopener noreferrer"
                                class="inline-flex w-fit items-center gap-1 font-medium text-foreground underline-offset-4 hover:text-primary hover:underline"
                            >
                                <span>{{ item.name }}</span>
                                <ExternalLinkIcon class="size-3 text-muted-foreground" />
                            </a>
                            <span class="text-xs leading-relaxed text-muted-foreground">{{ item.description }}</span>
                        </li>
                    </ul>
                </div>
            </CardContent>
        </Card>
    </div>
</template>
