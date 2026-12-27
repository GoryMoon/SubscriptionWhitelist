<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { AlertCircleIcon } from '@lucide/vue';
import { computed } from 'vue';
import SublistMark from '@/components/icons/SublistMark.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AppPageProps } from '@/types';

defineOptions({ layout: AppLayout });

const page = usePage<AppPageProps>();
const errorMessage = computed(() => page.props.error);
</script>

<template>
    <div class="flex flex-1 items-center justify-center py-12">
        <Card class="w-full max-w-md">
            <CardHeader class="justify-items-center gap-3 text-center">
                <SublistMark class="size-11 text-primary" />
                <CardTitle class="text-xl">Sign in to Sublist</CardTitle>
                <CardDescription>
                    Authorize with Twitch to manage your subscriber allowlist or add your game username to a streamer's
                    list.
                </CardDescription>
            </CardHeader>

            <CardContent class="flex flex-col gap-4">
                <Alert v-if="errorMessage" variant="destructive">
                    <AlertCircleIcon />
                    <AlertTitle>Sign-in failed</AlertTitle>
                    <AlertDescription>{{ errorMessage }}</AlertDescription>
                </Alert>

                <div
                    class="flex flex-col gap-2 rounded-lg border border-border bg-muted/40 p-3 text-xs text-muted-foreground"
                >
                    <p class="font-medium text-foreground">Permissions requested from Twitch</p>
                    <ul class="flex list-disc flex-col gap-1 pl-4">
                        <li>
                            <code class="font-mono">user:read:subscriptions</code> - verify your active subscriptions
                        </li>
                        <li>
                            <code class="font-mono">channel:read:subscriptions</code> - sync your channel's subscribers
                            (broadcasters)
                        </li>
                    </ul>
                </div>

                <Button as-child size="lg" class="w-full">
                    <a href="/auth/twitch/redirect">
                        <TwitchIcon data-icon="inline-start" />
                        Continue with Twitch
                    </a>
                </Button>
            </CardContent>

            <CardFooter class="justify-center text-center text-xs text-muted-foreground">
                <p>
                    By signing in, you agree to the
                    <Link
                        href="/terms"
                        class="font-medium text-foreground underline underline-offset-4 hover:text-primary"
                        >Terms of Service</Link
                    >
                    and
                    <Link
                        href="/privacy"
                        class="font-medium text-foreground underline underline-offset-4 hover:text-primary"
                        >Privacy Policy</Link
                    >.
                </p>
            </CardFooter>
        </Card>
    </div>
</template>
