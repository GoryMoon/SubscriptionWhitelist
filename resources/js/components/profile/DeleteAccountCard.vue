<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { Trash2Icon } from '@lucide/vue';
import { computed, ref } from 'vue';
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
import { Spinner } from '@/components/ui/spinner';

const props = defineProps<{
    loginName: string;
    entryCount: number;
    hasOwnedChannel: boolean;
    ownedChannelEntryCount: number;
    hasManagedChannels: boolean;
}>();

const deleteDialogOpen = ref(false);
const confirmLogin = ref('');
const keepAuditUsername = ref(false);
const deleting = ref(false);

const canConfirmDelete = computed(() => confirmLogin.value.trim() === props.loginName);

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

function onDeleteOpenChange(open: boolean): void {
    deleteDialogOpen.value = open;
    if (!open) {
        confirmLogin.value = '';
        keepAuditUsername.value = false;
    }
}
</script>

<template>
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
                                <span class="font-mono font-medium text-foreground">{{ loginName }}</span>
                                to confirm.
                            </DialogDescription>
                        </DialogHeader>

                        <form class="flex flex-col gap-4" @submit.prevent="deleteAccount">
                            <FieldGroup>
                                <Field>
                                    <FieldLabel for="confirm-login">Twitch login name</FieldLabel>
                                    <Input id="confirm-login" v-model="confirmLogin" :placeholder="loginName" />
                                    <FieldDescription>Must match exactly: {{ loginName }}</FieldDescription>
                                </Field>
                                <Field v-if="hasManagedChannels" orientation="horizontal">
                                    <Checkbox id="keep-audit-username" v-model="keepAuditUsername" />
                                    <FieldContent>
                                        <FieldLabel for="keep-audit-username">
                                            Keep my Twitch username in channel audit logs
                                        </FieldLabel>
                                        <FieldDescription>
                                            Leave unchecked to anonymize your username in audit logs for channels you
                                            manage.
                                        </FieldDescription>
                                    </FieldContent>
                                </Field>
                            </FieldGroup>

                            <DialogFooter>
                                <Button type="button" variant="outline" @click="onDeleteOpenChange(false)">
                                    Cancel
                                </Button>
                                <Button type="submit" variant="destructive" :disabled="!canConfirmDelete || deleting">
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
</template>
