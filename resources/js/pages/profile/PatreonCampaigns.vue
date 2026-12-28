<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { ArrowLeftIcon, CheckIcon, ExternalLinkIcon, UsersIcon } from '@lucide/vue';
import { computed, ref } from 'vue';
import PatreonIcon from '@/components/icons/PatreonIcon.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/AppLayout.vue';
import { safeExternalUrl } from '@/lib/url';
import type { PatreonCampaign } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    campaigns: PatreonCampaign[];
    selectedCampaignId: string | null;
}>();

const submittingId = ref<string | null>(null);

const campaignsWithSummary = computed(() =>
    props.campaigns.map((campaign) => ({
        ...campaign,
        safeUrl: safeExternalUrl(campaign.url),
        safeImageUrl: safeExternalUrl(campaign.imageUrl),
        plainSummary: stripHtml(campaign.summary),
    })),
);

function selectCampaign(id: string): void {
    if (submittingId.value) {
        return;
    }
    submittingId.value = id;
    router.post(
        '/profile/patreon/campaigns',
        { id },
        {
            onFinish: () => {
                submittingId.value = null;
            },
        },
    );
}

const htmlEntities: Record<string, string> = {
    '&amp;': '&',
    '&lt;': '<',
    '&gt;': '>',
    '&quot;': '"',
    '&#39;': "'",
    '&apos;': "'",
    '&nbsp;': ' ',
};

function stripHtml(raw: string): string {
    if (!raw) {
        return '';
    }
    return raw
        .replace(/<[^>]*>/g, ' ')
        .replace(/&#x([0-9a-f]+);/gi, (match, hex: string) => {
            const code = Number.parseInt(hex, 16);
            return Number.isNaN(code) || code < 0 || code > 0x10ffff ? match : String.fromCodePoint(code);
        })
        .replace(/&#(\d+);/g, (match, dec: string) => {
            const code = Number.parseInt(dec, 10);
            return Number.isNaN(code) || code < 0 || code > 0x10ffff ? match : String.fromCodePoint(code);
        })
        .replace(/&(amp|lt|gt|quot|#39|apos|nbsp);/g, (match) => htmlEntities[match] ?? match)
        .replace(/\s+/g, ' ')
        .trim();
}
</script>

<template>
    <div class="flex flex-col gap-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div class="flex flex-col gap-1">
                <h1 class="text-3xl font-bold tracking-tight">Select Patreon Campaign</h1>
                <p class="text-sm text-muted-foreground">
                    Choose which campaign Sublist should link to your broadcaster channel.
                </p>
            </div>
            <Button as-child variant="outline" size="sm">
                <Link href="/profile">
                    <ArrowLeftIcon data-icon="inline-start" />
                    Back to Profile
                </Link>
            </Button>
        </div>

        <Empty v-if="campaigns.length === 0" class="rounded-xl border border-dashed bg-card/50">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <PatreonIcon />
                </EmptyMedia>
                <EmptyTitle>No Patreon campaigns found</EmptyTitle>
                <EmptyDescription>
                    We couldn't find any creator campaigns on this Patreon account. Check your Patreon creator page and
                    try again.
                </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
                <Button as-child variant="outline">
                    <Link href="/profile">Return to Profile</Link>
                </Button>
            </EmptyContent>
        </Empty>

        <div v-else class="grid gap-4 md:grid-cols-2">
            <Card v-for="campaign in campaignsWithSummary" :key="campaign.id" class="flex flex-col overflow-hidden">
                <img
                    v-if="campaign.safeImageUrl"
                    :src="campaign.safeImageUrl"
                    :alt="campaign.vanity || campaign.creationName"
                    class="h-36 w-full border-b border-border object-cover"
                />

                <CardHeader>
                    <div class="flex items-start justify-between gap-2">
                        <div class="flex min-w-0 flex-col gap-1">
                            <CardTitle class="truncate">{{ campaign.vanity || 'Patreon Campaign' }}</CardTitle>
                            <CardDescription v-if="campaign.creationName" class="truncate">
                                {{ campaign.creationName }}
                            </CardDescription>
                        </div>
                        <Badge v-if="campaign.id === selectedCampaignId" variant="success">
                            <CheckIcon />
                            Selected
                        </Badge>
                    </div>
                </CardHeader>

                <CardContent class="flex flex-1 flex-col gap-3">
                    <div class="flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
                        <Badge variant="secondary">
                            <UsersIcon />
                            {{ campaign.patronCount }} patrons
                        </Badge>
                        <a
                            v-if="campaign.safeUrl"
                            :href="campaign.safeUrl"
                            target="_blank"
                            rel="noopener noreferrer"
                            class="inline-flex items-center gap-1 hover:text-primary"
                        >
                            View on Patreon
                            <ExternalLinkIcon class="size-3" />
                        </a>
                    </div>

                    <p v-if="campaign.plainSummary" class="line-clamp-4 text-sm leading-relaxed text-muted-foreground">
                        {{ campaign.plainSummary }}
                    </p>
                </CardContent>

                <CardFooter>
                    <Button
                        class="w-full"
                        :variant="campaign.id === selectedCampaignId ? 'outline' : 'default'"
                        :disabled="submittingId !== null"
                        @click="selectCampaign(campaign.id)"
                    >
                        <Spinner v-if="submittingId === campaign.id" data-icon="inline-start" />
                        {{
                            submittingId === campaign.id
                                ? 'Saving...'
                                : campaign.id === selectedCampaignId
                                  ? 'Use this campaign again'
                                  : 'Select campaign'
                        }}
                    </Button>
                </CardFooter>
            </Card>
        </div>
    </div>
</template>
