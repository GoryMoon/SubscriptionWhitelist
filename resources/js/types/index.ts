export type GlobalRole = 'user' | 'admin';

export type SyncOption = 'daily' | 'twice_weekly' | 'weekly';

export interface SharedUser {
    sqid: string;
    uid: string;
    name: string;
    displayName: string;
    avatarUrl: string | null;
    broadcasterType: string;
    role: GlobalRole;
    isBroadcaster: boolean;
    isAdmin: boolean;
    hasPatreon: boolean;
    patreonNeedsCampaign: boolean;
    ownedChannelSqid: string | null;
    channelTokenInvalid: boolean;
}

export interface AppPageProps {
    name: string;
    status: string | null;
    error: string | null;
    auth: {
        user: SharedUser | null;
    };
    [key: string]: unknown;
}

export interface BuildInfo {
    version: string;
    commit: string;
    shortCommit: string;
    buildTime: string;
    modified: boolean;
    goVersion: string;
    laravelVersion: string;
}

export interface HomeStats {
    activeChannels: number;
    activeEntries: number;
    totalRequests: number;
}

export interface SubscriberSummary {
    entryCount: number;
    validEntryCount: number;
    steamLinked: boolean;
}

export interface BroadcasterSummary {
    channelSqid: string | null;
    enabled: boolean;
    entryCount: number;
    validEntryCount: number;
    requests: number;
    lastSyncedAt: string | null;
    tokenValid: boolean;
    autoSync: boolean;
    syncOption: SyncOption | null;
    managedChannelCount: number;
}

export interface AdminSummary {
    totalChannels: number;
    enabledChannels: number;
    totalUsers: number;
    totalEntries: number;
}

export interface ProfileUser {
    uid: string;
    name: string;
    displayName: string;
    avatarUrl: string | null;
    broadcasterType: string;
    role: GlobalRole;
    isBroadcaster: boolean;
    isAdmin: boolean;
    channelTokenInvalid: boolean;
    createdAt: string;
}

export interface SteamAccount {
    steamId: string;
    name: string;
    profileUrl: string;
}

export interface PatreonAccount {
    patreonId: string;
    vanity: string | null;
    url: string | null;
    campaignId: string | null;
    tokenValid: boolean;
    needsCampaign: boolean;
}

export interface PatreonCampaign {
    id: string;
    vanity: string;
    creationName: string;
    patronCount: number;
    url: string;
    summary: string;
    imageUrl: string;
    creatorImage: string;
}

export interface ErrorInfo {
    status: number;
    message: string;
}

export interface SubscriberEntry {
    entrySqid: string;
    channelSqid: string;
    channelName: string;
    channelDisplayName: string;
    channelAvatarUrl: string | null;
    channelEnabled: boolean;
    username: string;
    minecraftUsername: string | null;
    minecraftUuid: string | null;
    steamLinked: boolean;
    valid: boolean;
    inGracePeriod: boolean;
    gracePeriodEndsAt: string | null;
    invalidatedAt: string | null;
    createdAt: string;
    updatedAt: string;
}

export interface ChannelSearchItem {
    name: string;
    displayName: string;
    avatarUrl: string | null;
}

export type ChannelInviteStatus = 'not_found' | 'disabled' | 'guest' | 'already_listed' | 'not_subscribed' | 'eligible';

export interface ChannelInviteChannel {
    sqid: string;
    name: string;
    displayName: string;
    avatarUrl: string | null;
    enabled: boolean;
    allowedPlans: string[];
}

export interface ChannelInviteExistingEntry {
    entrySqid: string;
    username: string;
    minecraftUsername: string | null;
    steamLinked: boolean;
    valid: boolean;
}

export interface MCUserSyncDonePayload {
    user_sqid?: string;
    entry_sqid: string;
    channel_sqid: string;
    username: string;
    uuid?: string;
    verified: boolean;
}
