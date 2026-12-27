<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ExternalLinkIcon } from '@lucide/vue';
import ContactEmailReveal from '@/components/ContactEmailReveal.vue';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/AppLayout.vue';

defineOptions({ layout: AppLayout });

defineProps<{
    siteUrl: string;
    contactEmailEncoded: string;
    rawStatsRetentionHours: number;
    hourlyStatsRetentionDays: number;
}>();
</script>

<template>
    <div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
        <div class="flex flex-col gap-1">
            <h1 class="text-3xl font-bold tracking-tight">Privacy Policy</h1>
            <p class="text-sm text-muted-foreground">
                How Sublist collects, processes, protects, and lets you export or delete your personal data under the EU
                General Data Protection Regulation (GDPR).
            </p>
        </div>

        <Card>
            <CardHeader>
                <CardTitle>Sublist Privacy Policy</CardTitle>
                <!-- Update the "Last updated" date whenever data handling or legal terms change. -->
                <CardDescription>Last updated: December 27, 2026 - Applies to {{ siteUrl }}</CardDescription>
            </CardHeader>

            <CardContent class="flex flex-col gap-5 text-sm leading-relaxed text-muted-foreground">
                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">1. Data Controller &amp; Overview</h2>
                    <p>
                        Sublist (<a
                            :href="siteUrl"
                            class="text-foreground underline underline-offset-4 hover:text-primary"
                            >{{ siteUrl }}</a
                        >) is an independent web service operated by <strong class="text-foreground">GoryMoon</strong>,
                        based in Sweden. For the purposes of the GDPR and applicable Swedish data protection law,
                        GoryMoon is the data controller for personal data processed through Sublist.
                    </p>
                    <p>
                        Sublist is not affiliated with, endorsed by, or sponsored by Twitch Interactive, Inc., Valve
                        Corporation (Steam), Patreon, Inc., or Mojang Studios / Microsoft Corporation. This policy
                        should be read alongside our
                        <Link href="/terms" class="text-foreground underline underline-offset-4 hover:text-primary"
                            >Terms of Service</Link
                        >.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-3">
                    <h2 class="text-base font-semibold text-foreground">
                        2. Personal Data We Collect &amp; Legal Bases
                    </h2>
                    <p>
                        We only process personal data that is strictly necessary to operate automated allowlists,
                        maintain account security, and monitor service health. Each category of processing relies on a
                        lawful basis under GDPR Article 6(1):
                    </p>
                    <ul class="flex list-disc flex-col gap-2.5 pl-5">
                        <li>
                            <strong class="text-foreground">Twitch account data</strong> (user ID, login name, display
                            name, profile avatar URL, broadcaster type, granted OAuth scopes, and encrypted access and
                            refresh tokens).
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Contract</strong> (Art. 6(1)(b)) — required
                                to authenticate you, verify active subscriptions, and synchronize broadcaster subscriber
                                lists.
                            </span>
                        </li>
                        <li>
                            <strong class="text-foreground">Allowlist entries &amp; Minecraft identifiers</strong>
                            (game usernames you submit to channel allowlists, subscription validity state, timestamps,
                            and resolved Mojang UUIDs and canonical Minecraft usernames).
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Contract</strong> (Art. 6(1)(b)) — required
                                to place you on requested game server allowlists and keep entries accurate when
                                usernames change.
                            </span>
                        </li>
                        <li>
                            <strong class="text-foreground">Steam account data (optional)</strong> (SteamID64, persona
                            name, and profile URL), collected only if you choose to link Steam.
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Consent</strong> (Art. 6(1)(a)) — you may
                                withdraw consent at any time by unlinking Steam on your Profile page.
                            </span>
                        </li>
                        <li>
                            <strong class="text-foreground">Patreon account data (optional, broadcasters)</strong>
                            (Patreon user ID, selected campaign ID, vanity name, campaign URL, and encrypted OAuth
                            access and refresh tokens), collected only when a broadcaster chooses to link Patreon.
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Consent</strong> (Art. 6(1)(a)) — you may
                                withdraw consent at any time by unlinking Patreon on your Profile page.
                            </span>
                        </li>
                        <li>
                            <strong class="text-foreground">Channel configuration &amp; audit logs</strong>
                            (broadcaster channel settings, delegated manager/moderator role assignments, sync run
                            history, and audit log records of management actions).
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Contract</strong> (Art. 6(1)(b)) and
                                <strong class="text-foreground">Legitimate interest</strong> (Art. 6(1)(f)) — operating
                                channel administration securely and providing accountability for configuration changes.
                            </span>
                        </li>
                        <li>
                            <strong class="text-foreground">Operational telemetry &amp; security logs</strong>
                            (short-term raw API request records including client IP addresses and
                            <code class="font-mono text-foreground">User-Agent</code> strings, aggregated hourly request
                            counts without IP addresses, transient rate-limiting counters, standard short-lived
                            reverse-proxy HTTP access logs, and self-hosted real-time WebSocket connections via Reverb
                            for live status updates).
                            <span class="block text-xs">
                                Legal basis: <strong class="text-foreground">Legitimate interest</strong> (Art. 6(1)(f))
                                — maintaining service availability, enforcing API rate limits, preventing abuse, and
                                displaying aggregate channel usage statistics.
                            </span>
                        </li>
                    </ul>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">3. Cookies &amp; Local Storage</h2>
                    <p>
                        Sublist uses only strictly necessary cookies required for authentication sessions, CSRF
                        protection, and core site functionality. Under the EU ePrivacy Directive and Swedish Electronic
                        Communications Act, these essential cookies do not require marketing consent. We do not use
                        advertising cookies, cross-site trackers, or third-party analytics SDKs, and we never sell
                        personal data.
                    </p>
                    <p>
                        Your light/dark theme preference is stored locally in your browser via
                        <code class="font-mono text-foreground">localStorage</code> under the key
                        <code class="font-mono text-foreground">sublist-theme</code> and is never transmitted to our
                        servers.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">
                        4. Public Allowlist Data, Third Parties &amp; Transfers
                    </h2>
                    <p>
                        <strong class="text-foreground">What allowlist endpoints expose:</strong> Sublist&rsquo;s core
                        function is serving automated allowlists to game servers. When you add a username to a channel
                        or link Steam, only the identifiers required for that format (such as Minecraft usernames,
                        Minecraft UUIDs, or SteamID64 values) are returned by that channel&rsquo;s public API endpoint.
                        Sublist never publishes your OAuth tokens, Twitch user ID, or account metadata on public list
                        endpoints.
                    </p>
                    <p>
                        <strong class="text-foreground">External service providers:</strong> To deliver the service,
                        Sublist exchanges the minimum required data with Twitch (login, subscription checks, token
                        revocation), Mojang / Microsoft (Minecraft username and UUID resolution), Valve / Steam (account
                        verification and persona lookup when linked), and Patreon (supporter membership lookup when
                        linked by a broadcaster).
                    </p>
                    <p>
                        <strong class="text-foreground">International transfers:</strong> Some of these third-party
                        services operate outside the European Economic Area (EEA), including in the United States. Where
                        data is transmitted to them to fulfill your request, transfers are governed by each
                        provider&rsquo;s respective privacy framework, adequacy decisions (such as the EU–U.S. Data
                        Privacy Framework where applicable), or standard contractual clauses. We may also disclose data
                        if legally required by a competent authority.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">5. Data Retention</h2>
                    <ul class="flex list-disc flex-col gap-1.5 pl-5">
                        <li>
                            <strong class="text-foreground">Account &amp; linked integrations:</strong> Retained only
                            while your Sublist account remains active. Deleting your account immediately removes your
                            profile, linked Steam/Patreon records, and allowlist entries (and your owned channel, if you
                            are a broadcaster), and attempts to revoke your Twitch OAuth token.
                        </li>
                        <li>
                            <strong class="text-foreground">Operational API statistics:</strong> Raw request records
                            (including IP addresses and <code class="font-mono text-foreground">User-Agent</code>
                            strings) are automatically pruned after
                            <strong class="text-foreground">{{ rawStatsRetentionHours }} hours</strong>, and aggregated
                            hourly rollups (containing no IP addresses) are automatically pruned after
                            <strong class="text-foreground">{{ hourlyStatsRetentionDays }} days</strong>.
                        </li>
                        <li>
                            <strong class="text-foreground">Audit logs:</strong> Retained for channel security and
                            operational accountability. When you delete your account, your
                            <code class="font-mono text-foreground">actor_user_id</code> reference is cleared (<code
                                class="font-mono text-foreground"
                                >NULL</code
                            >), decoupling historical action records from your deleted account. Channel managers may
                            optionally choose whether to keep or anonymize their username in channel audit logs when
                            deleting their account (anonymized by default).
                        </li>
                        <li>
                            <strong class="text-foreground">Backups &amp; proxy logs:</strong> Automated database
                            backups and reverse-proxy HTTP access logs rotate on short schedules and are overwritten
                            automatically.
                        </li>
                        <li>
                            <strong class="text-foreground">Sessions &amp; caches:</strong> Authentication sessions,
                            CSRF tokens, and cached allowlist responses expire automatically on short rolling windows.
                        </li>
                    </ul>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">6. Your Rights Under the GDPR</h2>
                    <p>
                        Because Sublist operates under EU/EEA and Swedish data protection law, you have the following
                        rights regarding your personal data:
                    </p>
                    <ul class="flex list-disc flex-col gap-1.5 pl-5">
                        <li>
                            <strong class="text-foreground"
                                >Right of access (Art. 15) &amp; data portability (Art. 20):</strong
                            >
                            You can download a structured, machine-readable UTF-8
                            <code class="font-mono text-foreground">.zip</code> archive of your personal data (JSON,
                            CSV, and a README explaining all fields) directly from your
                            <Link
                                href="/profile"
                                class="text-foreground underline underline-offset-4 hover:text-primary"
                                >Profile page</Link
                            >. Exports exclude OAuth secrets and other users&rsquo; personal data in line with Article
                            20(4).
                        </li>
                        <li>
                            <strong class="text-foreground">Right to rectification (Art. 16):</strong> Profile details
                            are refreshed automatically when you sign in with Twitch, and you can update or remove your
                            allowlist usernames and linked accounts at any time.
                        </li>
                        <li>
                            <strong class="text-foreground">Right to erasure (Art. 17):</strong> You can permanently
                            delete your account and associated data at any time from your
                            <Link
                                href="/profile"
                                class="text-foreground underline underline-offset-4 hover:text-primary"
                                >Profile page</Link
                            >.
                        </li>
                        <li>
                            <strong class="text-foreground">Right to withdraw consent (Art. 7(3)):</strong> For optional
                            integrations (Steam and Patreon), you can unlink the integration at any time from your
                            Profile page without affecting your core Twitch login.
                        </li>
                        <li>
                            <strong class="text-foreground"
                                >Right to restriction (Art. 18) &amp; objection (Art. 21):</strong
                            >
                            You may contact us to request restriction of processing or object to processing based on
                            legitimate interests.
                        </li>
                        <li>
                            <strong class="text-foreground">Right to lodge a complaint (Art. 77):</strong> If you
                            believe your personal data has been handled unlawfully, you have the right to file a
                            complaint with your local supervisory authority. In Sweden, this is
                            <a
                                href="https://www.imy.se"
                                target="_blank"
                                rel="noopener noreferrer"
                                class="inline-flex items-center gap-1 text-foreground underline underline-offset-4 hover:text-primary"
                            >
                                Integritetsskyddsmyndigheten (IMY)
                                <ExternalLinkIcon class="size-3" /> </a
                            >. For users in the United Kingdom under the UK GDPR, the supervisory authority is the
                            <a
                                href="https://ico.org.uk"
                                target="_blank"
                                rel="noopener noreferrer"
                                class="inline-flex items-center gap-1 text-foreground underline underline-offset-4 hover:text-primary"
                            >
                                Information Commissioner&rsquo;s Office (ICO)
                                <ExternalLinkIcon class="size-3" /> </a
                            >.
                        </li>
                    </ul>
                    <p>
                        <strong class="text-foreground">International &amp; US users:</strong> Sublist does not sell or
                        share personal information for cross-context behavioral advertising, and we extend our
                        self-service data export and account deletion tools to all users worldwide regardless of
                        location.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">7. Children&rsquo;s Privacy</h2>
                    <p>
                        Sublist is not directed to children under 13 (or any higher minimum age required by Twitch or
                        local law, such as under GDPR Article 8). We do not knowingly collect personal data from
                        children without required authorization. If we learn that such data has been collected, we will
                        delete it promptly upon notice.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">8. Security Measures</h2>
                    <p>
                        We apply technical and organizational safeguards proportional to the data we hold, including
                        encrypting stored Twitch and Patreon OAuth tokens at rest using AES-256-GCM, enforcing TLS
                        encryption in transit, applying CSRF protection on state-changing requests, scoping OAuth
                        permissions to the minimum required, isolating per-channel access via role-based authorization,
                        and enforcing rate limits on public and account endpoints.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-3">
                    <h2 class="text-base font-semibold text-foreground">9. Policy Updates &amp; Contact</h2>
                    <p>
                        We may update this Privacy Policy as Sublist evolves or legal requirements change. Material
                        updates will be reflected by updating the &ldquo;Last updated&rdquo; date at the top of this
                        page. If you have questions or wish to exercise any privacy right, contact us by email:
                    </p>
                    <ContactEmailReveal :encoded-email="contactEmailEncoded" />
                </section>
            </CardContent>
        </Card>
    </div>
</template>
