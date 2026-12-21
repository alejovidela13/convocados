
/* ========================================
   CONVOCADOS - CONTROLADOR DE FORMULARIOS
   ======================================== */

(function () {
    "use strict";

    const states = new WeakMap();

    let nextErrorId = 1;


    /* ========================================
       OBTENER FORMULARIO
       ======================================== */

    function getForm(target) {
        const form = typeof target === "string"
            ? document.getElementById(target)
            : target;

        return form instanceof HTMLFormElement
            ? form
            : null;
    }


    /* ========================================
       ESTADO DEL FORMULARIO
       ======================================== */

    function getState(form) {
        if (!states.has(form)) {
            states.set(form, {
                initialized: false,
                attempted: false,
                submitting: false,
                errors: new Map(),
                buttons: new Map(),
                previousBusy: null
            });
        }

        return states.get(form);
    }


    /* ========================================
       OBTENER CAMPOS
       ======================================== */

    function getFields(form) {
        return Array.from(form.elements).filter(
            field =>
                (
                    field instanceof HTMLInputElement ||
                    field instanceof HTMLSelectElement ||
                    field instanceof HTMLTextAreaElement
                ) &&
                field.willValidate
        );
    }


    /* ========================================
       MENSAJES DE VALIDACIÓN
       ======================================== */

    function getValidationMessage(field) {
        const validity = field.validity;

        if (validity.valid) {
            return "";
        }

        if (validity.customError) {
            return field.validationMessage;
        }

        if (validity.valueMissing) {
            if (field.type === "checkbox") {
                return "Debés marcar esta opción.";
            }

            if (
                field.type === "radio" ||
                field instanceof HTMLSelectElement
            ) {
                return "Seleccioná una opción.";
            }

            return "Este campo es obligatorio.";
        }

        if (validity.typeMismatch) {
            if (field.type === "email") {
                return "Ingresá un correo electrónico válido.";
            }

            if (field.type === "url") {
                return "Ingresá una dirección URL válida.";
            }

            return "Ingresá un valor válido.";
        }

        if (validity.tooShort) {
            return "Ingresá al menos " +
                field.minLength + " caracteres.";
        }

        if (validity.tooLong) {
            return "Ingresá como máximo " +
                field.maxLength + " caracteres.";
        }

        if (validity.rangeUnderflow) {
            return "El valor mínimo permitido es " +
                field.min + ".";
        }

        if (validity.rangeOverflow) {
            return "El valor máximo permitido es " +
                field.max + ".";
        }

        if (validity.patternMismatch) {
            return field.dataset.patternMessage ||
                "El formato ingresado no es válido.";
        }

        if (validity.stepMismatch) {
            return "Ingresá un valor permitido.";
        }

        if (validity.badInput) {
            return "Ingresá un valor válido.";
        }

        return field.validationMessage ||
            "Revisá el valor ingresado.";
    }


    /* ========================================
       MOSTRAR ERROR
       ======================================== */

    function showError(field, message, source = "client") {
        const form = field.form;

        if (!form) {
            return;
        }

        const state = getState(form);

        clearError(field);

        const error = document.createElement("div");

        let errorId;

        do {
            errorId = "convocados-form-error-" +
                nextErrorId++;
        } while (document.getElementById(errorId));

        error.id = errorId;
        error.className = "form-error";
        error.textContent = String(message);

        const previousInvalid =
            field.getAttribute("aria-invalid");

        const previousInvalidClass =
            field.classList.contains("is-invalid");

        const previousValidClass =
            field.classList.contains("is-valid");

        const descriptions = (
            field.getAttribute("aria-describedby") || ""
        ).split(/\s+/).filter(Boolean);

        descriptions.push(error.id);

        field.setAttribute(
            "aria-describedby",
            descriptions.join(" ")
        );

        field.setAttribute("aria-invalid", "true");

        field.classList.remove("is-valid");
        field.classList.add("is-invalid");

        const group = field.closest(".form-group") ||
            field.closest(".form-check") ||
            field.closest(".form-fieldset");

        if (group) {
            group.appendChild(error);
        } else {
            field.insertAdjacentElement(
                "afterend",
                error
            );
        }

        state.errors.set(field, {
            element: error,
            source: source,
            previousInvalid: previousInvalid,
            previousInvalidClass: previousInvalidClass,
            previousValidClass: previousValidClass
        });
    }


    /* ========================================
       LIMPIAR ERROR
       ======================================== */

    function clearError(field) {
        const form = field.form;

        if (!form) {
            return;
        }

        const state = getState(form);
        const error = state.errors.get(field);

        if (!error) {
            return;
        }

        const descriptions = (
            field.getAttribute("aria-describedby") || ""
        ).split(/\s+/).filter(
            id => id && id !== error.element.id
        );

        if (descriptions.length > 0) {
            field.setAttribute(
                "aria-describedby",
                descriptions.join(" ")
            );
        } else {
            field.removeAttribute("aria-describedby");
        }

        if (error.previousInvalid === null) {
            field.removeAttribute("aria-invalid");
        } else {
            field.setAttribute(
                "aria-invalid",
                error.previousInvalid
            );
        }

        field.classList.toggle(
            "is-invalid",
            error.previousInvalidClass
        );

        field.classList.toggle(
            "is-valid",
            error.previousValidClass
        );

        error.element.remove();

        state.errors.delete(field);
    }


    /* ========================================
       LIMPIAR TODOS LOS ERRORES
       ======================================== */

    function clearErrors(target) {
        const form = getForm(target);

        if (!form) {
            return;
        }

        const state = getState(form);

        for (const field of state.errors.keys()) {
            clearError(field);
        }
    }


    /* ========================================
       VALIDAR CAMPO
       ======================================== */

    function validateField(field) {
        if (!field.willValidate) {
            clearError(field);

            return true;
        }

        const state = getState(field.form);
        const existing = state.errors.get(field);

        // Mantener errores del servidor hasta que
        // el usuario modifique el campo.
        if (existing?.source === "server") {
            return false;
        }

        const message = getValidationMessage(field);

        if (message) {
            showError(field, message);

            return false;
        }

        clearError(field);

        return true;
    }


    /* ========================================
       VALIDAR FORMULARIO COMPLETO
       ======================================== */

    function validate(target, options = {}) {
        const form = getForm(target);

        if (!form) {
            return false;
        }

        const state = getState(form);

        state.attempted = true;

        let firstInvalid = null;

        for (const field of getFields(form)) {
            if (!validateField(field)) {
                firstInvalid ||= field;
            }
        }

        if (firstInvalid && options.focus !== false) {
            firstInvalid.focus();
        }

        return firstInvalid === null;
    }


    /* ========================================
       ERRORES RECIBIDOS DEL SERVIDOR
       ======================================== */

    function setErrors(target, errors) {
        const form = getForm(target);

        if (!form || !errors || typeof errors !== "object") {
            return [];
        }

        const state = getState(form);

        state.attempted = true;

        clearErrors(form);

        const fields = getFields(form);
        const unmatched = [];

        let firstInvalid = null;

        for (const [name, message] of Object.entries(errors)) {
            const field = fields.find(
                item => item.name === name
            );

            if (!field) {
                unmatched.push(name);

                continue;
            }

            const text = Array.isArray(message)
                ? message.join(" ")
                : String(message ?? "");

            if (!text.trim()) {
                continue;
            }

            showError(field, text, "server");

            firstInvalid ||= field;
        }

        if (firstInvalid) {
            firstInvalid.focus();
        }

        return unmatched;
    }


    /* ========================================
       ESTADO DE PROCESAMIENTO
       ======================================== */

    function setSubmitting(
        target,
        submitting,
        label = "Procesando..."
    ) {
        const form = getForm(target);

        if (!form) {
            return false;
        }

        const state = getState(form);

        if (state.submitting === Boolean(submitting)) {
            return false;
        }

        state.submitting = Boolean(submitting);

        if (submitting) {
            state.previousBusy =
                form.getAttribute("aria-busy");

            form.setAttribute("aria-busy", "true");

            form.dataset.submitting = "true";

            const buttons = Array.from(form.elements)
                .filter(
                    element =>
                        element instanceof HTMLButtonElement &&
                        element.type === "submit"
                );

            for (const button of buttons) {
                state.buttons.set(button, {
                    disabled: button.disabled,
                    nodes: Array.from(button.childNodes)
                });

                if (!button.disabled) {
                    button.disabled = true;

                    button.textContent =
                        button.dataset.loadingText || label;
                }
            }
        } else {
            if (state.previousBusy === null) {
                form.removeAttribute("aria-busy");
            } else {
                form.setAttribute(
                    "aria-busy",
                    state.previousBusy
                );
            }

            delete form.dataset.submitting;

            for (const [button, original] of state.buttons) {
                button.disabled = original.disabled;

                button.replaceChildren(
                    ...original.nodes
                );
            }

            state.buttons.clear();
        }

        return true;
    }


    /* ========================================
       RESTABLECER ESTADO
       ======================================== */

    function resetState(target) {
        const form = getForm(target);

        if (!form) {
            return;
        }

        const state = getState(form);

        clearErrors(form);

        setSubmitting(form, false);

        state.attempted = false;
    }


    /* ========================================
       INICIALIZAR FORMULARIO
       ======================================== */

    function initialize(target) {
        const form = getForm(target);

        if (!form) {
            return false;
        }

        const state = getState(form);

        if (state.initialized) {
            return true;
        }

        state.initialized = true;

        // Sustituir los mensajes emergentes nativos
        // por los mensajes del sistema de diseño.
        form.noValidate = true;

        function handleFieldChange(event) {
            const field = event.target;

            if (!getFields(form).includes(field)) {
                return;
            }

            const affectedFields =
                field.type === "radio" && field.name
                    ? getFields(form).filter(
                        item =>
                            item.type === "radio" &&
                            item.name === field.name
                    )
                    : [field];

            for (const item of affectedFields) {
                const hadError = state.errors.has(item);

                clearError(item);

                if (state.attempted || hadError) {
                    validateField(item);
                }
            }
        }

        form.addEventListener(
            "input",
            handleFieldChange
        );

        form.addEventListener(
            "change",
            handleFieldChange
        );

        form.addEventListener("submit", function (event) {
            if (state.submitting) {
                event.preventDefault();

                return;
            }

            if (!validate(form)) {
                event.preventDefault();

                return;
            }

            // Los formularios tradicionales conservan
            // su mecanismo de envío nativo.
            if (form.dataset.formMode !== "async") {
                return;
            }

            event.preventDefault();

            // Capturar los datos antes de deshabilitar
            // los botones de envío.
            const data = event.submitter
                ? new FormData(form, event.submitter)
                : new FormData(form);

            setSubmitting(form, true);

            form.dispatchEvent(
                new CustomEvent("convocados:formsubmit", {
                    bubbles: true,
                    detail: {
                        form: form,
                        data: data,
                        submitter: event.submitter
                    }
                })
            );
        });

        form.addEventListener("reset", function (event) {
            if (state.submitting) {
                event.preventDefault();

                return;
            }

            queueMicrotask(function () {
                if (!event.defaultPrevented) {
                    resetState(form);
                }
            });
        });

        return true;
    }


    /* ========================================
       INICIALIZACIÓN AUTOMÁTICA
       ======================================== */

    function initializeAll() {
        document.querySelectorAll(
            "form[data-form]"
        ).forEach(initialize);
    }

    if (document.readyState === "loading") {
        document.addEventListener(
            "DOMContentLoaded",
            initializeAll
        );
    } else {
        initializeAll();
    }


    /* ========================================
       API PÚBLICA
       ======================================== */

    window.ConvocadosForms = Object.freeze({

        initialize: initialize,

        validate: validate,

        setErrors: setErrors,

        clearErrors: clearErrors,

        setSubmitting: setSubmitting,

        resetState: resetState,

        isSubmitting: function (target) {
            const form = getForm(target);

            return form
                ? getState(form).submitting
                : false;
        }

    });

})();
