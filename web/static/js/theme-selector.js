
/* ========================================
   CONVOCADOS - SELECTOR DE APARIENCIA
   ======================================== */

(function () {
    "use strict";

    function initializeThemeSelectors() {

        const controller = window.ConvocadosTheme;

        if (!controller) {
            return;
        }

        const selectors = Array.from(
            document.querySelectorAll(
                "[data-theme-selector]"
            )
        );

        if (selectors.length === 0) {
            return;
        }

        /* ========================================
           ACTUALIZAR ESTADO VISUAL
           ======================================== */

        function updateSelectors() {

            const preference =
                controller.getPreference();

            selectors.forEach(function (selector) {

                const options = selector.querySelectorAll(
                    "[data-theme-option]"
                );

                const icons = selector.querySelectorAll(
                    "[data-theme-icon]"
                );

                options.forEach(function (option) {

                    const selected =
                        option.dataset.themeOption ===
                        preference;

                    option.setAttribute(
                        "aria-pressed",
                        String(selected)
                    );

                });

                icons.forEach(function (icon) {

                    icon.toggleAttribute(
                     "hidden",
                      icon.dataset.themeIcon !== preference
                     );

                });

            });

        }

        /* ========================================
           CERRAR SELECTOR
           ======================================== */

        function closeSelector(selector, restoreFocus) {

            selector.open = false;

            if (restoreFocus) {

                const trigger = selector.querySelector(
                    "summary"
                );

                if (trigger) {
                    trigger.focus();
                }

            }

        }

        /* ========================================
           INTERACCIÓN CON LOS SELECTORES
           ======================================== */

        selectors.forEach(function (selector) {

            selector.addEventListener(
                "click",
                function (event) {

                    const option = event.target.closest(
                        "[data-theme-option]"
                    );

                    if (!option || !selector.contains(option)) {
                        return;
                    }

                    controller.setPreference(
                        option.dataset.themeOption
                    );

                    closeSelector(selector, true);

                }
            );

            selector.addEventListener(
                "keydown",
                function (event) {

                    if (
                        event.key === "Escape" &&
                        selector.open
                    ) {

                        event.preventDefault();
                        event.stopPropagation();

                        closeSelector(selector, true);

                    }

                }
            );

            selector.addEventListener(
                "toggle",
                function () {

                    if (!selector.open) {
                        return;
                    }

                    selectors.forEach(function (other) {

                        if (other !== selector) {
                            closeSelector(other, false);
                        }

                    });

                }
            );

        });

        /* ========================================
           CLIC FUERA DEL SELECTOR
           ======================================== */

        document.addEventListener(
            "click",
            function (event) {

                selectors.forEach(function (selector) {

                    if (
                        selector.open &&
                        !selector.contains(event.target)
                    ) {

                        closeSelector(selector, false);

                    }

                });

            }
        );

        /* ========================================
           SINCRONIZACIÓN DE APARIENCIA
           ======================================== */

        window.addEventListener(
            "convocados:themechange",
            updateSelectors
        );

        updateSelectors();

    }

    /* ========================================
       INICIALIZACIÓN
       ======================================== */

    if (document.readyState === "loading") {

        document.addEventListener(
            "DOMContentLoaded",
            initializeThemeSelectors,
            { once: true }
        );

    } else {

        initializeThemeSelectors();

    }

})();
