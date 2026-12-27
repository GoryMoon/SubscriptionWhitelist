<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import ContactEmailReveal from '@/components/ContactEmailReveal.vue';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/AppLayout.vue';

defineOptions({ layout: AppLayout });

defineProps<{
    siteUrl: string;
    contactEmailEncoded: string;
}>();
</script>

<template>
    <div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
        <div class="flex flex-col gap-1">
            <h1 class="text-3xl font-bold tracking-tight">Terms of Service</h1>
            <p class="text-sm text-muted-foreground">
                The terms and conditions governing your use of Sublist at {{ siteUrl }}.
            </p>
        </div>

        <Card>
            <CardHeader>
                <CardTitle>Sublist Terms of Service</CardTitle>
                <!-- Update the "Last updated" date whenever data handling or legal terms change. -->
                <CardDescription>Last updated: December 27, 2026 - Applies to {{ siteUrl }}</CardDescription>
            </CardHeader>

            <CardContent class="flex flex-col gap-5 text-sm leading-relaxed text-muted-foreground">
                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">1. Acceptance &amp; Eligibility</h2>
                    <p>
                        By accessing or using Sublist (<a
                            :href="siteUrl"
                            class="text-foreground underline underline-offset-4 hover:text-primary"
                            >{{ siteUrl }}</a
                        >), you agree to be bound by these Terms of Service and all applicable laws and regulations. If
                        you do not agree with these terms, please do not use the service.
                    </p>
                    <p>
                        To sign in and link game usernames, you must hold a valid Twitch account and meet the minimum
                        age required by Twitch&rsquo;s terms of service (and any higher age required by law in your
                        country to agree to online services, or have verifiable parental consent where required).
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">
                        2. Description of Service &amp; Non-Affiliation
                    </h2>
                    <p>
                        Sublist provides automated allowlist synchronization and public allowlist API endpoints for game
                        servers, connecting Twitch subscriptions and optional Patreon supporter lists with game
                        identifiers such as Minecraft usernames/UUIDs and SteamID64 values.
                    </p>
                    <p>
                        Sublist is an independent project operated by GoryMoon and is not affiliated with, endorsed by,
                        or sponsored by Twitch, Steam, Patreon, Mojang, or any of their affiliates.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">3. Accounts &amp; Third-Party Integrations</h2>
                    <p>
                        You are responsible for maintaining the security of your Twitch account and any external
                        accounts (Steam, Patreon) you link to Sublist. Sublist relies on third-party APIs whose
                        availability, rate limits, and policies are outside our control.
                    </p>
                    <p>
                        You agree to submit only usernames and account links that you own or are authorized to submit.
                        You may disconnect optional integrations or permanently delete your Sublist account at any time
                        from your
                        <Link href="/profile" class="text-foreground underline underline-offset-4 hover:text-primary"
                            >Profile page</Link
                        >.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">
                        4. Public Allowlist Endpoints &amp; Broadcaster Responsibilities
                    </h2>
                    <p>
                        Broadcasters who enable allowlist endpoints are responsible for how those lists are configured
                        and consumed on their game servers, including managing delegated managers/moderators, having
                        permission and an appropriate lawful basis for any custom usernames they manually add or import
                        to their channel allowlist, and ensuring their use complies with applicable community rules and
                        game server licenses.
                    </p>
                    <p>
                        Sublist does not guarantee uninterrupted synchronization with Twitch, Patreon, Steam, or Mojang
                        and is not responsible for players temporarily gaining or losing game server access due to
                        upstream API delays, token revocations, or outages.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">5. Acceptable Use &amp; Rate Limits</h2>
                    <p>You agree not to:</p>
                    <ul class="flex list-disc flex-col gap-1.5 pl-5">
                        <li>Circumvent, overwhelm, or abuse API rate limits or automated sync mechanisms.</li>
                        <li>
                            Attempt unauthorized access to another user&rsquo;s account, another channel&rsquo;s
                            management interface, or Sublist&rsquo;s underlying infrastructure.
                        </li>
                        <li>
                            Use Sublist for unlawful, fraudulent, abusive, or harassing activity, or to disrupt the
                            experience of other users.
                        </li>
                        <li>
                            Scrape, mirror, or redistribute third-party usernames exposed via allowlist endpoints for
                            purposes unrelated to operating the authorized game server.
                        </li>
                    </ul>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">
                        6. Service Availability, Modifications &amp; Termination
                    </h2>
                    <p>
                        We reserve the right to modify, suspend, or discontinue any part of Sublist (including API
                        formats, sync schedules, or optional integrations) at any time. We may also suspend or revoke
                        access for accounts or automated clients that violate these terms or threaten service stability.
                    </p>
                    <p>
                        We may revise these Terms of Service as the service evolves. Material changes will be reflected
                        by the &ldquo;Last updated&rdquo; date above. Continued use of Sublist after changes take effect
                        constitutes acceptance of the updated terms.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">
                        7. Disclaimer of Warranties &amp; Limitation of Liability
                    </h2>
                    <p>
                        To the fullest extent permitted by applicable law, Sublist is provided on an &ldquo;as is&rdquo;
                        and &ldquo;as available&rdquo; basis without warranties of any kind, whether express or implied,
                        including warranties of uninterrupted availability, accuracy of third-party API data,
                        merchantability, or fitness for a particular purpose.
                    </p>
                    <p>
                        To the fullest extent permitted by applicable law, Sublist and its maintainer shall not be
                        liable for any indirect, incidental, special, consequential, or punitive damages, or for loss of
                        data, game server downtime, or loss of access resulting from your use of or inability to use the
                        service. Nothing in these terms limits or excludes any liability or statutory consumer rights
                        that cannot lawfully be excluded or limited under Swedish or EU mandatory law.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">8. Privacy</h2>
                    <p>
                        Your use of Sublist is also governed by our
                        <Link href="/privacy" class="text-foreground underline underline-offset-4 hover:text-primary"
                            >Privacy Policy</Link
                        >, which explains what personal data we collect, our legal bases under the GDPR, how long we
                        retain data, and how to export or delete your account.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-2">
                    <h2 class="text-base font-semibold text-foreground">9. Governing Law &amp; Jurisdiction</h2>
                    <p>
                        These Terms of Service are governed by and construed in accordance with the laws of Sweden. Any
                        disputes arising out of or in connection with these terms shall be subject to the jurisdiction
                        of the Swedish courts, without prejudice to any mandatory consumer protection jurisdiction
                        rights you may have in your country of residence within the European Union or EEA.
                    </p>
                </section>

                <Separator />

                <section class="flex flex-col gap-3">
                    <h2 class="text-base font-semibold text-foreground">10. Contact</h2>
                    <p>If you have questions about these Terms of Service, contact us by email:</p>
                    <ContactEmailReveal :encoded-email="contactEmailEncoded" />
                </section>
            </CardContent>
        </Card>
    </div>
</template>
