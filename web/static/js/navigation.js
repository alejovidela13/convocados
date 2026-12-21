
/* ========================================
   CONVOCADOS - NAVEGACIÓN PÚBLICA
   ======================================== */

(function () {

    "use strict";

    function initializeNavigation() {

        const header = document.querySelector(
            "[data-public-header]"
        );

        if (!header) {
            return;
        }

        const toggle = header.querySelector(
            "[data-nav-toggle]"
        );

        const navigation = header.querySelector(
            "[data-public-navigation]"
        );

        if (!toggle || !navigation) {
            return;
        }

        const icons = toggle.querySelectorAll(
            "[data-nav-icon]"
        );

        const desktopMedia = window.matchMedia(
            "(min-width: 1024px)"
        );

        let isOpen = false;


        /* ========================================
           ACTUALIZACIÓN DEL ESTADO VISUAL
           ======================================== */

        function updateNavigation() {

            const isDesktop = desktopMedia.matches;

            const isVisible = isDesktop || isOpen;

            navigation.hidden = !isVisible;

            toggle.hidden = isDesktop;

            toggle.setAttribute(
                "aria-expanded",
                String(isVisible)
            );

            toggle.setAttribute(
                "aria-label",
                isOpen
                    ? "Cerrar menú de navegación"
                    : "Abrir menú de navegación"
            );

            icons.forEach(function (icon) {

                const activeIcon = isOpen
                    ? "close"
                    : "menu";

                icon.toggleAttribute(
                    "hidden",
                    icon.dataset.navIcon !== activeIcon
                );

            });

        }


        /* ========================================
           APERTURA Y CIERRE
           ======================================== */

        function openNavigation() {

            if (desktopMedia.matches) {
                return;
            }

            isOpen = true;

            updateNavigation();

        }

        function closeNavigation(restoreFocus = false) {

            if (desktopMedia.matches) {
                return;
            }

            const focusWasInside = navigation.contains(
                document.activeElement
            );

            isOpen = false;

            updateNavigation();

            if (restoreFocus || focusWasInside) {
                toggle.focus();
            }

        }

        function toggleNavigation() {

            if (isOpen) {
                closeNavigation(true);
            } else {
                openNavigation();
            }

        }


        /* ========================================
           EVENTOS DEL MENÚ
           ======================================== */

        toggle.addEventListener(
            "click",
            toggleNavigation
        );


        /* Cerrar al presionar Escape */

        header.addEventListener(
            "keydown",
            function (event) {

                if (
                    event.key === "Escape" &&
                    isOpen &&
                    !desktopMedia.matches
                ) {

                    event.preventDefault();

                    closeNavigation(true);

                }

            }
        );


        /* Cerrar al hacer clic fuera del encabezado */

        document.addEventListener(
            "click",
            function (event) {

                if (
                    isOpen &&
                    !desktopMedia.matches &&
                    !header.contains(event.target)
                ) {

                    closeNavigation();

                }

            }
        );


        /* Cerrar al seleccionar un enlace funcional */

        navigation.addEventListener(
            "click",
            function (event) {

                const link = event.target.closest(
                    "a[href]"
                );

                if (
                    link &&
                    isOpen &&
                    !desktopMedia.matches
                ) {

                    closeNavigation();

                }

            }
        );


        /* ========================================
           CAMBIOS DE TAMAÑO DE PANTALLA
           ======================================== */

        function handleViewportChange() {

            const focusWasInside = navigation.contains(
                document.activeElement
            );

            const toggleHadFocus =
                document.activeElement === toggle;

            isOpen = false;

            updateNavigation();

            if (!desktopMedia.matches && focusWasInside) {

                toggle.focus();

            } else if (
                desktopMedia.matches &&
                toggleHadFocus
            ) {

                const firstLink = navigation.querySelector(
                    "a[href]"
                );

                if (firstLink) {
                    firstLink.focus();
                }

            }

        }

        if (desktopMedia.addEventListener) {

            desktopMedia.addEventListener(
                "change",
                handleViewportChange
            );

        } else {

            desktopMedia.addListener(
                handleViewportChange
            );

        }


        /* ========================================
           INICIALIZACIÓN
           ======================================== */

        header.dataset.navReady = "true";

        updateNavigation();

    }


    /* Esperar a que el documento esté disponible */

    if (document.readyState === "loading") {

        document.addEventListener(
            "DOMContentLoaded",
            initializeNavigation,
            { once: true }
        );

    } else {

        initializeNavigation();

    }

})();
