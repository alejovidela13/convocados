
/* ========================================
   CONVOCADOS - CONTROLADOR DE MODALES
   ======================================== */

(function () {
    "use strict";

    const initialized = new WeakSet();
    const previousFocus = new WeakMap();

    let activeModal = null;


    /* ========================================
       OBTENER MODAL
       ======================================== */

    function getModal(target) {
        const modal = typeof target === "string"
            ? document.getElementById(target)
            : target;

        if (!(modal instanceof HTMLDialogElement)) {
            return null;
        }

        if (!modal.classList.contains("modal")) {
            return null;
        }

        return modal;
    }


    /* ========================================
       INICIALIZAR MODAL
       ======================================== */

    function initializeModal(modal) {
        if (initialized.has(modal)) {
            return;
        }

        initialized.add(modal);

        let pointerStartedOutside = false;

        // Detectar el inicio de un clic fuera del modal.
        modal.addEventListener("pointerdown", function (event) {
            pointerStartedOutside =
                event.target === modal &&
                isOutsideModal(modal, event);
        });

        // Cierre opcional mediante el fondo.
        modal.addEventListener("click", function (event) {
            const shouldClose =
                modal.dataset.modalBackdrop === "true" &&
                pointerStartedOutside &&
                event.target === modal &&
                isOutsideModal(modal, event);

            pointerStartedOutside = false;

            if (shouldClose) {
                closeModal(modal, "cancel");
            }
        });

        // Cierre mediante la tecla Escape.
        modal.addEventListener("cancel", function (event) {
            event.preventDefault();

            closeModal(modal, "cancel");
        });

        // Acciones posteriores al cierre.
        modal.addEventListener("close", function () {
            if (modal.open) {
                return;
            }

            if (activeModal === modal) {
                activeModal = null;
            }

            const opener = previousFocus.get(modal);

            previousFocus.delete(modal);

            if (
                !activeModal &&
                opener instanceof HTMLElement &&
                opener.isConnected &&
                !opener.matches(":disabled")
            ) {
                opener.focus({
                    preventScroll: true
                });
            }

            modal.dispatchEvent(
                new CustomEvent("convocados:modalclose", {
                    bubbles: true,
                    detail: {
                        id: modal.id,
                        result: modal.returnValue
                    }
                })
            );
        });
    }


    /* ========================================
       DETECTAR CLIC EXTERIOR
       ======================================== */

    function isOutsideModal(modal, event) {
        const rect = modal.getBoundingClientRect();

        return (
            event.clientX < rect.left ||
            event.clientX > rect.right ||
            event.clientY < rect.top ||
            event.clientY > rect.bottom
        );
    }


    /* ========================================
       ABRIR MODAL
       ======================================== */

    function openModal(target, opener = document.activeElement) {
        const modal = getModal(target);

        if (!modal || !modal.isConnected) {
            return false;
        }

        if (modal.open) {
            return false;
        }

        if (activeModal && activeModal.open) {
            return false;
        }

        if (document.querySelector("dialog:modal")) {
            return false;
        }

        initializeModal(modal);

        previousFocus.set(modal, opener);

        modal.returnValue = "";

        try {
            modal.showModal();
        } catch (error) {
            previousFocus.delete(modal);

            console.error(
                "No se pudo abrir el modal:",
                error
            );

            return false;
        }

        activeModal = modal;

        modal.dispatchEvent(
            new CustomEvent("convocados:modalopen", {
                bubbles: true,
                detail: {
                    id: modal.id
                }
            })
        );

        return true;
    }


    /* ========================================
       CERRAR MODAL
       ======================================== */

    function closeModal(target, result = "cancel") {
        const modal = getModal(target);

        if (!modal || !modal.open) {
            return false;
        }

        modal.close(String(result));

        return true;
    }


    /* ========================================
       CONTROL DE BOTONES
       ======================================== */

    document.addEventListener("click", function (event) {
        if (!(event.target instanceof Element)) {
            return;
        }

        // Botones de apertura.
        const openButton = event.target.closest(
            "[data-modal-open]"
        );

        if (openButton) {
            if (
                openButton.matches(":disabled") ||
                openButton.getAttribute("aria-disabled") === "true"
            ) {
                return;
            }

            event.preventDefault();

            openModal(
                openButton.dataset.modalOpen,
                openButton
            );

            return;
        }

        // Botones de cierre.
        const closeButton = event.target.closest(
            "[data-modal-close]"
        );

        if (closeButton) {
            if (
                closeButton.matches(":disabled") ||
                closeButton.getAttribute("aria-disabled") === "true"
            ) {
                return;
            }

            const modal = closeButton.closest(
                "dialog.modal"
            );

            if (!modal) {
                return;
            }

            event.preventDefault();

            const result =
                closeButton.dataset.modalClose || "cancel";

            closeModal(modal, result);
        }
    });


    /* ========================================
       API PÚBLICA
       ======================================== */

    window.ConvocadosModal = Object.freeze({
        open: openModal,
        close: closeModal,

        isOpen: function (target) {
            const modal = getModal(target);

            return Boolean(modal && modal.open);
        },

        getActive: function () {
            return activeModal && activeModal.open
                ? activeModal
                : null;
        }
    });

})();
