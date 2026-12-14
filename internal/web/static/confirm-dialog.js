import { LitElement, html, css } from './lit-all.min.js'
import { controls } from './styles.js'

class ConfirmDialog extends LitElement {
    static properties = {
        request: { state: true },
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

            footer {
                display: flex;
                justify-content: flex-end;
                gap: 8px;
            }
        `,
    ]

    async open(request) {
        this.request = request
        await this.updateComplete
        this.renderRoot.querySelector('dialog').showModal()
    }

    close() {
        this.renderRoot.querySelector('dialog').close()
    }

    accept() {
        this.close()
        this.request.confirm()
    }

    render() {
        return html`
            <dialog>
                <p>${this.request?.title}</p>
                <footer>
                    <button autofocus @click=${this.close}>Cancel</button>
                    <button class="primary" @click=${this.accept}>${this.request?.action}</button>
                </footer>
            </dialog>
        `
    }
}

customElements.define('confirm-dialog', ConfirmDialog)
