
/* ========================================
   CONVOCADOS - CONTROLADOR DE TOASTS
   ======================================== */

(function () {
    "use strict";

    /* ========================================
       CONFIGURACIÓN
       ======================================== */

    const MAX_VISIBLE = 3;
    const EXIT_DURATION = 200;

    const TYPES = Object.freeze({
        success: {
            cssClass: "toast-success",
            icon: "check",
            duration: 5000
        },

        error: {
            cssClass: "toast-danger",
            icon: "circle-alert",
            duration: 0
        },

        warning: {
            cssClass: "toast-warning",
            icon: "circle-alert",
            duration: 8000
        },

        info: {
            cssClass: "toast-info",
            icon: "info",
            duration: 5000
        }
    });

    const queue = [];
    const visible = new Map();

    let container = null;
    let nextId = 1;


    /* ========================================
       CONTENEDOR
       ======================================== */

    function getContainer() {
        if (container && container.isConnected) {
            return container;
        }

        container = document.createElement("div");

        container.className = "toast-container";

        container.setAttribute(
            "aria-label",
            "Notificaciones"
        );

        document.body.appendChild(container);

        return container;
    }


    /* ========================================
       CREACIÓN DE ELEMENTOS
       ======================================== */

    function createElement(tag, className, text) {
        const element = document.createElement(tag);

        if (className) {
            element.className = className;
        }

        if (text !== undefined) {
            element.textContent = text;
        }

        return element;
    }


    /* ========================================
       TEMPORIZADORES
       ======================================== */

    function pauseTimer(item) {
        if (item.timer === null) {
            return;
        }

        window.clearTimeout(item.timer);

        item.timer = null;

        item.remaining = Math.max(
            0,
            item.remaining -
                (performance.now() - item.startedAt)
        );
    }


    function resumeTimer(item) {
        if (
            item.closing ||
            item.duration === 0 ||
            item.timer !== null ||
            item.pauseReasons.size > 0
        ) {
            return;
        }

        if (item.remaining <= 0) {
            dismiss(item.id);
            return;
        }

        item.startedAt = performance.now();

        item.timer = window.setTimeout(function () {
            item.timer = null;

            dismiss(item.id);

        }, item.remaining);
    }


    function pause(item, reason) {
        item.pauseReasons.add(reason);

        pauseTimer(item);
    }


    function resume(item, reason) {
        item.pauseReasons.delete(reason);

        resumeTimer(item);
    }


    /* ========================================
       CONSTRUIR NOTIFICACIÓN
       ======================================== */

    function buildToast(item) {
        const config = TYPES[item.type];

        const toast = createElement(
            "div",
            "toast " + config.cssClass
        );

        toast.dataset.toastId = String(item.id);

        const iconContainer = createElement(
            "div",
            "toast-icon"
        );

        iconContainer.setAttribute(
            "aria-hidden",
            "true"
        );

        const icon = createElement(
            "span",
            "icon icon-" + config.icon + " icon-lg"
        );

        iconContainer.appendChild(icon);

        const content = createElement(
            "div",
            "toast-content"
        );

        content.setAttribute(
            "role",
            item.type === "error" ? "alert" : "status"
        );

        content.setAttribute("aria-atomic", "true");

        const closeButton = createElement(
            "button",
            "close-button"
        );

        closeButton.type = "button";

        closeButton.setAttribute(
            "aria-label",
            "Cerrar notificación"
        );

        const closeIcon = createElement(
            "span",
            "icon icon-x"
        );

        closeIcon.setAttribute("aria-hidden", "true");

        closeButton.appendChild(closeIcon);

        closeButton.addEventListener(
            "click",
            function () {
                dismiss(item.id);
            }
        );

        toast.append(
            iconContainer,
            content,
            closeButton
        );

        // Pausar mientras el cursor está encima.
        toast.addEventListener(
            "mouseenter",
            function () {
                pause(item, "hover");
            }
        );

        toast.addEventListener(
            "mouseleave",
            function () {
                resume(item, "hover");
            }
        );

        // Pausar durante la navegación por teclado.
        toast.addEventListener(
            "focusin",
            function (event) {
                if (
                    event.relatedTarget instanceof HTMLElement &&
                    !toast.contains(event.relatedTarget)
                ) {
                    item.previousFocus = event.relatedTarget;
                }

                pause(item, "focus");
            }
        );

        toast.addEventListener(
            "focusout",
            function (event) {
                if (!toast.contains(event.relatedTarget)) {
                    resume(item, "focus");
                }
            }
        );

        item.content = content;

        return toast;
    }


    /* ========================================
       MOSTRAR NOTIFICACIONES EN ESPERA
       ======================================== */

    function processQueue() {
        while (
            visible.size < MAX_VISIBLE &&
            queue.length > 0
        ) {
            const item = queue.shift();

            item.element = buildToast(item);

            visible.set(item.id, item);

            getContainer().appendChild(item.element);

            // Incorporar el mensaje después de montar
            // la región accesible.
            window.requestAnimationFrame(function () {
                if (item.closing) {
                    return;
                }

                const title = createElement(
                    "div",
                    "toast-title",
                    item.title
                );

                item.content.appendChild(title);

                if (item.message) {
                    const message = createElement(
                        "div",
                        "toast-message",
                        item.message
                    );

                    item.content.appendChild(message);
                }

                if (document.hidden) {
                    pause(item, "hidden");
                }

                resumeTimer(item);
            });
        }
    }


    /* ========================================
       GENERAR NOTIFICACIÓN
       ======================================== */

    function show(type, title, message = "", options = {}) {
        if (!Object.hasOwn(TYPES, type)) {
            throw new TypeError(
                "Tipo de notificación no válido"
            );
        }

        const safeTitle = String(title ?? "").trim();
        const safeMessage = String(message ?? "").trim();

        if (!safeTitle) {
            throw new TypeError(
                "La notificación requiere un título"
            );
        }

        const config = TYPES[type];

        const duration = options.duration ?? config.duration;

        if (
            !Number.isFinite(duration) ||
            duration < 0 ||
            duration > 2147483647
        ) {
            throw new TypeError(
                "Duración de notificación no válida"
            );
        }

        const item = {
            id: nextId++,

            type: type,
            title: safeTitle,
            message: safeMessage,

            duration: duration,
            remaining: duration,

            timer: null,
            startedAt: 0,
            exitTimer: null,

            pauseReasons: new Set(),

            closing: false,
            element: null,
            content: null,
            previousFocus: null
        };

        queue.push(item);

        processQueue();

        return item.id;
    }


    /* ========================================
       ELIMINAR NOTIFICACIÓN
       ======================================== */

    function removeItem(item) {
        if (!visible.has(item.id)) {
            return;
        }

        pauseTimer(item);

        window.clearTimeout(item.exitTimer);

        const hadFocus = item.element.contains(
            document.activeElement
        );

        item.element.remove();

        visible.delete(item.id);

        if (hadFocus) {
            const previous = item.previousFocus;

            if (
                previous instanceof HTMLElement &&
                previous.isConnected &&
                !previous.matches(":disabled")
            ) {
                previous.focus({
                    preventScroll: true
                });
            }

            if (document.activeElement === document.body) {
                document.getElementById("main-content")
                    ?.focus({ preventScroll: true });
            }
        }

        processQueue();
    }


    /* ========================================
       CERRAR NOTIFICACIÓN
       ======================================== */

    function dismiss(id) {
        const queuedIndex = queue.findIndex(
            item => item.id === id
        );

        if (queuedIndex !== -1) {
            queue.splice(queuedIndex, 1);

            return true;
        }

        const item = visible.get(id);

        if (!item || item.closing) {
            return false;
        }

        item.closing = true;

        pauseTimer(item);

        const reducedMotion = window.matchMedia(
            "(prefers-reduced-motion: reduce)"
        ).matches;

        if (reducedMotion) {
            removeItem(item);

            return true;
        }

        item.element.classList.add("is-leaving");

        item.element.addEventListener(
            "animationend",
            function onAnimationEnd(event) {
                if (
                    event.target === item.element &&
                    event.animationName === "toast-exit"
                ) {
                    item.element.removeEventListener(
                        "animationend",
                        onAnimationEnd
                    );

                    removeItem(item);
                }
            }
        );

        // Respaldo si la animación no se ejecuta.
        item.exitTimer = window.setTimeout(function () {
            removeItem(item);

        }, EXIT_DURATION);

        return true;
    }


    /* ========================================
       LIMPIAR TODAS LAS NOTIFICACIONES
       ======================================== */

    function clear() {
        queue.length = 0;

        for (const item of visible.values()) {
            dismiss(item.id);
        }
    }


    /* ========================================
       VISIBILIDAD DE LA PESTAÑA
       ======================================== */

    document.addEventListener(
        "visibilitychange",
        function () {
            for (const item of visible.values()) {
                if (document.hidden) {
                    pause(item, "hidden");
                } else {
                    resume(item, "hidden");
                }
            }
        }
    );


    /* ========================================
       API PÚBLICA
       ======================================== */

    window.ConvocadosToast = Object.freeze({

        show: show,

        success: function (title, message, options) {
            return show(
                "success", title, message, options
            );
        },

        error: function (title, message, options) {
            return show(
                "error", title, message, options
            );
        },

        warning: function (title, message, options) {
            return show(
                "warning", title, message, options
            );
        },

        info: function (title, message, options) {
            return show(
                "info", title, message, options
            );
        },

        dismiss: dismiss,

        clear: clear,

        getState: function () {
            return {
                visible: visible.size,
                queued: queue.length
            };
        }

    });

})();
