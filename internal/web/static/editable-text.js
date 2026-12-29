import { LitElement, html, css } from './lit-all.min.js'
import { emit } from './html.js'
import { controls } from './styles.js'

// Text that reads as text, and becomes an input when it is clicked.
class EditableText extends LitElement {
    static properties = {
        value: {},
        placeholder: {},
        multiline: { type: Boolean },
        required: { type: Boolean },
        draft: { state: true }, // Null while it only shows the text.
    }

    static styles = [
        controls,
        css`
            :host {
                display: block;
                min-width: 0;
            }

            .text,
            input,
            textarea {
                box-sizing: border-box;
                width: 100%;
                min-height: 0;
                padding: 2px 6px;
                border: 1px solid transparent;
                border-radius: 6px;
                line-height: 1.4;
            }

            .text {
                cursor: text;
                white-space: pre-wrap;
                overflow-wrap: anywhere;
            }

            .text:hover {
                background: rgb(31 42 28 / 5%);
            }

            .empty {
                color: var(--muted);
            }

            input,
            textarea {
                display: block;
                border-color: var(--pale);
                background: #fff;
                color: var(--text);
            }

            textarea {
                field-sizing: content;
            }
        `,
    ]

    constructor() {
        super()
        this.value = ''
        this.draft = null
    }

    async edit() {
        // Selecting the text to copy it is not a wish to change it.
        if (String(window.getSelection())) {
            return
        }

        this.draft = this.value
        await this.updateComplete
        const field = this.renderRoot.querySelector('input, textarea')
        field.focus()
        field.setSelectionRange(field.value.length, field.value.length)
    }

    stop() {
        this.draft = null
    }

    save() {
        // Escape has already stopped it.
        if (this.draft === null) {
            return
        }

        const value = this.multiline ? this.draft : this.draft.trim()
        this.stop()

        if (value !== this.value && (value || !this.required)) {
            emit(this, 'commit', value)
        }
    }

    key(event) {
        if (event.key === 'Escape') {
            event.preventDefault()
            this.stop()
        } else if (event.key === 'Enter' && (!this.multiline || event.metaKey || event.ctrlKey)) {
            event.preventDefault()
            this.save()
        }
    }

    render() {
        if (this.draft === null) {
            return html`
                <div
                    class="text ${this.value ? '' : 'empty'}"
                    tabindex="0"
                    @click=${this.edit}
                    @keydown=${(event) => event.key === 'Enter' && (event.preventDefault(), this.edit())}
                >${this.value || this.placeholder}</div>
            `
        }

        const type = (event) => (this.draft = event.target.value)

        return this.multiline
            ? html`<textarea
                  aria-label=${this.placeholder}
                  rows=${this.draft.split('\n').length + 1}
                  .value=${this.draft}
                  @input=${type}
                  @blur=${this.save}
                  @keydown=${this.key}
              ></textarea>`
            : html`<input aria-label=${this.placeholder} .value=${this.draft} @input=${type} @blur=${this.save} @keydown=${this.key} />`
    }
}

customElements.define('editable-text', EditableText)
