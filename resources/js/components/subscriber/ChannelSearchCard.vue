<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { SearchIcon } from '@lucide/vue';
import { onClickOutside, useDebounceFn } from '@vueuse/core';
import { cn } from 'cn';
import { ref, watch } from 'vue';
import UserAvatar from '@/components/UserAvatar.vue';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group';
import { Kbd } from '@/components/ui/kbd';
import { Spinner } from '@/components/ui/spinner';
import type { ChannelSearchItem } from '@/types';

const searchContainer = ref<HTMLElement | null>(null);
const searchQuery = ref('');
const searchResults = ref<ChannelSearchItem[]>([]);
const searchOpen = ref(false);
const searching = ref(false);
const searchError = ref<string | null>(null);
const selectedIndex = ref(0);
const lastSearchedQuery = ref('');

onClickOutside(searchContainer, () => {
    searchOpen.value = false;
});

watch(searchResults, () => {
    selectedIndex.value = 0;
});

const fetchChannels = useDebounceFn(async (query: string) => {
    const trimmed = query.trim();
    if (!trimmed) {
        searchResults.value = [];
        lastSearchedQuery.value = '';
        searchOpen.value = false;
        searchError.value = null;
        return;
    }

    searching.value = true;
    searchError.value = null;
    try {
        const response = await fetch(`/subscriber/channels/search?q=${encodeURIComponent(trimmed)}`, {
            credentials: 'same-origin',
            headers: { Accept: 'application/json' },
        });
        if (searchQuery.value.trim() !== trimmed) {
            return;
        }
        if (!response.ok) {
            searchResults.value = [];
            lastSearchedQuery.value = trimmed;
            searchError.value = response.status === 429 ? 'Too many searches. Slow down a moment.' : 'Search failed.';
            searchOpen.value = true;
            return;
        }
        const data = (await response.json()) as { channels: ChannelSearchItem[] };
        if (searchQuery.value.trim() !== trimmed) {
            return;
        }
        searchResults.value = data.channels ?? [];
        lastSearchedQuery.value = trimmed;
        searchOpen.value = true;
    } catch {
        if (searchQuery.value.trim() !== trimmed) {
            return;
        }
        searchResults.value = [];
        lastSearchedQuery.value = trimmed;
        searchError.value = 'Could not reach search endpoint.';
        searchOpen.value = true;
    } finally {
        if (searchQuery.value.trim() === trimmed) {
            searching.value = false;
        }
    }
}, 250);

watch(searchQuery, (val) => {
    if (val.trim() !== lastSearchedQuery.value) {
        searchResults.value = [];
        selectedIndex.value = 0;
    }
    fetchChannels(val);
});

function goToChannel(name: string): void {
    const clean = name.trim().replace(/^@/, '');
    if (!clean) {
        return;
    }
    searchOpen.value = false;
    router.visit(`/channel/${encodeURIComponent(clean)}`);
}

function submitSearch(): void {
    if (searchOpen.value && searchResults.value.length > 0 && lastSearchedQuery.value === searchQuery.value.trim()) {
        const picked = searchResults.value[selectedIndex.value] ?? searchResults.value[0];
        goToChannel(picked.name);
        return;
    }
    goToChannel(searchQuery.value);
}

function onSearchFocus(): void {
    if (searchResults.value.length > 0 || searchError.value) {
        searchOpen.value = true;
    }
}

function moveSelection(delta: number): void {
    const len = searchResults.value.length;
    if (!searchOpen.value || len === 0) {
        return;
    }
    selectedIndex.value = (selectedIndex.value + delta + len) % len;
}
</script>

<template>
    <Card class="overflow-visible">
        <CardHeader>
            <CardTitle class="text-base">Find a Channel</CardTitle>
            <CardDescription>
                Search enabled Twitch channels or type an exact login name and press Enter to join.
            </CardDescription>
        </CardHeader>
        <CardContent>
            <form ref="searchContainer" class="relative flex flex-col gap-2 sm:flex-row" @submit.prevent="submitSearch">
                <div class="relative flex-1">
                    <InputGroup>
                        <InputGroupAddon align="inline-start">
                            <SearchIcon />
                        </InputGroupAddon>
                        <InputGroupInput
                            v-model="searchQuery"
                            type="search"
                            role="combobox"
                            aria-autocomplete="list"
                            aria-controls="channel-search-results"
                            :aria-expanded="searchOpen"
                            placeholder="Search by Twitch channel name..."
                            @focus="onSearchFocus"
                            @keydown.down.prevent="moveSelection(1)"
                            @keydown.up.prevent="moveSelection(-1)"
                            @keydown.escape="searchOpen = false"
                        />
                        <InputGroupAddon v-if="searching" align="inline-end">
                            <Spinner />
                        </InputGroupAddon>
                    </InputGroup>
                    <div
                        v-if="
                            searchOpen && (searching || searchError || searchResults.length > 0 || searchQuery.trim())
                        "
                        id="channel-search-results"
                        role="listbox"
                        class="absolute top-full right-0 left-0 z-20 mt-1.5 max-h-72 overflow-y-auto rounded-lg border border-border bg-popover text-popover-foreground shadow-md"
                    >
                        <div v-if="searching" class="flex items-center gap-2 px-3 py-2.5 text-xs text-muted-foreground">
                            <Spinner />
                            Searching channels...
                        </div>
                        <div v-else-if="searchError" class="px-3 py-2.5 text-xs text-destructive">
                            {{ searchError }}
                        </div>
                        <template v-else-if="searchResults.length > 0">
                            <button
                                v-for="(ch, index) in searchResults"
                                :key="ch.name"
                                type="button"
                                role="option"
                                :aria-selected="index === selectedIndex"
                                :class="
                                    cn(
                                        'flex w-full items-center gap-3 px-3 py-2 text-left text-sm transition-colors',
                                        index === selectedIndex ? 'bg-muted' : 'hover:bg-muted/60',
                                    )
                                "
                                @mouseenter="selectedIndex = index"
                                @click="goToChannel(ch.name)"
                            >
                                <UserAvatar size="sm" :src="ch.avatarUrl" :name="ch.displayName" />
                                <div class="min-w-0 flex-1">
                                    <div class="truncate font-medium">{{ ch.displayName }}</div>
                                    <div class="truncate text-xs text-muted-foreground">@{{ ch.name }}</div>
                                </div>
                                <Kbd v-if="index === selectedIndex" class="hidden shrink-0 sm:inline-flex">↵</Kbd>
                            </button>
                        </template>
                        <div v-else class="px-3 py-2.5 text-xs text-muted-foreground">
                            No enabled channels matched &ldquo;{{ searchQuery.trim() }}&rdquo;. Press Enter to open
                            directly.
                        </div>
                    </div>
                </div>
                <Button type="submit" :disabled="!searchQuery.trim()">Open channel</Button>
            </form>
        </CardContent>
    </Card>
</template>
