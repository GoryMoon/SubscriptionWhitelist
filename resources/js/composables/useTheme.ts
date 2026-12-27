import { useColorMode } from '@vueuse/core';
import { computed } from 'vue';

export type ThemePreference = 'light' | 'dark' | 'auto';

const mode = useColorMode<ThemePreference>({
    storageKey: 'sublist-theme',
    emitAuto: true,
    attribute: 'class',
    selector: 'html',
    initialValue: 'auto',
});

export function useTheme() {
    const resolvedTheme = computed<'light' | 'dark'>(() => {
        if (mode.state.value === 'dark') {
            return 'dark';
        }
        return 'light';
    });

    function setTheme(next: ThemePreference): void {
        mode.value = next;
    }

    return {
        mode,
        resolvedTheme,
        setTheme,
    };
}
