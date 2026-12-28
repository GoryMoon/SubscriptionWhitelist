<script setup lang="ts">
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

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
</script>

<template>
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
            Showing 6 of 17 supported endpoint variants - including Minecraft UUID/Twitch combinations, Steam CSV/JSON,
            and Patreon CSV/Newline. Full copyable URLs are available on your channel’s Links page once set up.
        </p>
    </section>
</template>
