
/* ========================================
   CONVOCADOS - CONTROLADOR DE APARIENCIA
   ======================================== */

(function () {
    "use strict";

    const STORAGE_KEY = "convocados.theme";
    const DEFAULT_PREFERENCE = "auto";

    const VALID_PREFERENCES = new Set([
        "light",
        "dark",
        "auto"
    ]);

    const root = document.documentElement;

    const systemTheme = window.matchMedia(
        "(prefers-color-scheme: dark)"
    );

    /* ========================================
       VALIDACIÓN DE PREFERENCIAS
       ======================================== */

    function normalizePreference(value) {
        return VALID_PREFERENCES.has(value)
            ? value
            : DEFAULT_PREFERENCE;
    }

    /* ========================================
       ALMACENAMIENTO LOCAL
       ======================================== */

    function readPreference() {
        try {
            const stored = window.localStorage.getItem(
                STORAGE_KEY
            );

            return normalizePreference(stored);
        } catch {
            return DEFAULT_PREFERENCE;
        }
    }

    function savePreference(preference) {
        try {
            window.localStorage.setItem(
                STORAGE_KEY,
                preference
            );
        } catch {
            // La apariencia seguirá funcionando aunque
            // el almacenamiento local no esté disponible.
        }
    }

    /* ========================================
       RESOLUCIÓN DE APARIENCIA
       ======================================== */

    let currentPreference = readPreference();

    function resolveTheme(preference) {
        if (preference === "auto") {
            return systemTheme.matches
                ? "dark"
                : "light";
        }

        return preference;
    }

    /* ========================================
       APLICACIÓN DE APARIENCIA
       ======================================== */

    function applyTheme() {
        const resolvedTheme = resolveTheme(
            currentPreference
        );

        root.dataset.theme = resolvedTheme;

        root.dataset.themePreference =
            currentPreference;

        window.dispatchEvent(
            new CustomEvent("convocados:themechange", {
                detail: {
                    preference: currentPreference,
                    theme: resolvedTheme
                }
            })
        );
    }

    /* ========================================
       CAMBIO DE PREFERENCIA
       ======================================== */

    function setPreference(preference) {
        currentPreference = normalizePreference(
            preference
        );

        savePreference(currentPreference);

        applyTheme();

        return currentPreference;
    }

    function getPreference() {
        return currentPreference;
    }

    function getTheme() {
        return resolveTheme(currentPreference);
    }

    /* ========================================
       CAMBIOS DEL SISTEMA OPERATIVO
       ======================================== */

    function handleSystemThemeChange() {
        if (currentPreference === "auto") {
            applyTheme();
        }
    }

    if (
        typeof systemTheme.addEventListener ===
        "function"
    ) {
        systemTheme.addEventListener(
            "change",
            handleSystemThemeChange
        );
    } else if (
        typeof systemTheme.addListener ===
        "function"
    ) {
        systemTheme.addListener(
            handleSystemThemeChange
        );
    }

    /* ========================================
       SINCRONIZACIÓN ENTRE PESTAÑAS
       ======================================== */

    window.addEventListener("storage", function (event) {
        try {
            if (
                event.storageArea !== window.localStorage
            ) {
                return;
            }
        } catch {
            return;
        }

        if (
            event.key !== STORAGE_KEY &&
            event.key !== null
        ) {
            return;
        }

        currentPreference = readPreference();

        applyTheme();
    });

    /* ========================================
       INTERFAZ PÚBLICA DEL CONTROLADOR
       ======================================== */

    window.ConvocadosTheme = Object.freeze({
        setPreference,
        getPreference,
        getTheme
    });

    /* ========================================
       INICIALIZACIÓN
       ======================================== */

    applyTheme();

})();
