export function safeExternalUrl(raw: string | null | undefined): string | undefined {
    if (!raw) {
        return undefined;
    }

    try {
        const parsed = new URL(raw);
        if (parsed.protocol === 'https:' || parsed.protocol === 'http:') {
            return parsed.href;
        }
    } catch {
        return undefined;
    }

    return undefined;
}
