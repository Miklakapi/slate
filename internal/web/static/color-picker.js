import { LitElement, html, css } from './lit-all.min.js'
import { emit } from './html.js'
import { colorNames, colors, controls } from './styles.js'

class ColorPicker extends LitElement {
    static properties = {
        value: {},
    }

    static styles = [
        controls,
        colors,
        css`
            :host {
                display: flex;
                justify-content: space-between;
                gap: 4px;
            }

            button {
                display: grid;
                place-items: center;
                width: 24px;
                height: 24px;
                min-height: 0;
                padding: 0;
                border-radius: 50%;
            }

            button[aria-pressed='true'] {
                border: 2px solid var(--accent);
            }
        `,
    ]

    render() {
        return colorNames.map(
            (color) => html`
                <button
                    type="button"
                    data-color=${color}
                    aria-label=${color}
                    aria-pressed=${color === this.value}
                    @click=${() => emit(this, 'pick', color)}
                >
                    <span class="dot"></span>
                </button>
            `,
        )
    }
}

customElements.define('color-picker', ColorPicker)
