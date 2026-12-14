import { LitElement, html, css } from './lit-all.min.js'
import { controls } from './styles.js'

class ConfirmDialog extends LitElement {
    static properties = {
        request: { state: true },
        typed: { state: true },
    }

    static styles = [
        controls,
        css`
            dialog {
                width: min(360px, 90vw);
                box-sizing: border-box;
                padding: 24px;
                border: 1px solid var(--line);
                border-radius: 20px;
                background: #fff;
                color: var(--text);
            }

            dialog::backdrop {
                background: rgb(31 42 28 / 30%);
                backdrop-filter: blur(4px);
            }

            p {
                margin: 0 0 20px;
                overflow-wrap: anywhere;
            }

            input {
                width: 100%;
                margin-bottom: 16px;
            }

            button:disabled {
                cursor: default;
                opacity: 0.5;
            }

            footer {
                display: flex;
                justify-content: flex-end;
                gap: 8px;
            }
        `,
    ]

    // A request may ask for a field, whose value goes to confirm. With mustType
    // only that exact text lets through.
    async open(request) {
        this.request = request
        this.typed = ''
        await this.updateComplete
        this.renderRoot.querySelector('dialog').showModal()
    }

    close() {
        this.renderRoot.querySelector('dialog').close()
    }

    accept(event) {
        event.preventDefault()
        this.close()
        this.request.confirm(this.typed)
    }

    render() {
        const { title, action, field, mustType, danger } = this.request ?? {}

        return html`
            <dialog>
                <form @submit=${this.accept}>
                    <p>${title}</p>
                    ${field ? this.renderField(field) : ''}
                    <footer>
                        <button type="button" ?autofocus=${!field} @click=${this.close}>Cancel</button>
                        <button class=${danger ? 'danger' : 'primary'} ?disabled=${mustType !== undefined && this.typed !== mustType}>${action}</button>
                    </footer>
                </form>
            </dialog>
        `
    }

    renderField({ type, label, minlength = 0 }) {
        return html`
            <input
                type=${type}
                aria-label=${label}
                placeholder=${label}
                minlength=${minlength}
                autocomplete=${type === 'password' ? 'new-password' : 'off'}
                required
                autofocus
                .value=${this.typed}
                @input=${(event) => (this.typed = event.target.value)}
            />
        `
    }
}

customElements.define('confirm-dialog', ConfirmDialog)
