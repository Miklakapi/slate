import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change, emit, sortable } from './html.js'
import { colorNames, colors, controls, glass } from './styles.js'

class SpaceMenu extends LitElement {
    static properties = {
        spaces: { attribute: false },
        current: { attribute: false },
        me: { attribute: false },
        adding: { state: true },
        color: { state: true },
    }

    static styles = [
        controls,
        glass,
        colors,
        css`
            :host {
                display: flex;
            }

            nav {
                display: flex;
                flex-direction: column;
                gap: 4px;
                width: 100%;
                padding: 12px;
                box-sizing: border-box;
                overflow: auto;
            }

            .brand {
                display: flex;
                align-items: center;
                gap: 10px;
                padding: 4px 8px 16px;
                font-size: 20px;
                font-weight: 700;
            }

            a {
                display: flex;
                align-items: center;
                gap: 10px;
                padding: 8px 12px;
                border-radius: 12px;
                color: inherit;
                text-decoration: none;
                overflow-wrap: anywhere;
            }

            a:hover {
                background: rgb(255 255 255 / 60%);
            }

            a[aria-current='page'] {
                background: #fff;
                box-shadow: 0 2px 8px rgb(31 42 28 / 8%);
                font-weight: 600;
            }

            form {
                display: flex;
                flex-direction: column;
                gap: 8px;
                padding: 4px;
            }

            .choices {
                display: flex;
                justify-content: space-between;
            }

            .choices button {
                display: grid;
                place-items: center;
                width: 30px;
                height: 30px;
                padding: 0;
                border-radius: 50%;
            }

            .choices button[aria-pressed='true'] {
                border: 2px solid var(--accent);
            }

            .dot {
                display: inline-block;
            }

            footer {
                display: flex;
                align-items: center;
                justify-content: space-between;
                margin-top: auto;
                padding: 12px 8px 0;
                color: var(--muted);
            }
        `,
    ]

    constructor() {
        super()
        this.adding = false
        this.color = colorNames[0]
    }

    add(event) {
        event.preventDefault()
        change(this, 'POST', 'spaces', { name: new FormData(event.target).get('name'), color: this.color })
        this.adding = false
    }

    async showForm() {
        this.adding = true
        await this.updateComplete
        this.renderRoot.querySelector('input').focus()
    }

    render() {
        return html`
            <nav class="glass">
                <div class="brand"><img src="logo.svg" alt="" width="28" height="28" /> Slate</div>
                ${repeat(
                    this.spaces,
                    (space) => space.id,
                    (space) => this.renderSpace(space),
                )}
                ${this.adding ? this.renderForm() : html`<button class="quiet" @click=${this.showForm}>+ New space</button>`}
                <footer>
                    <span>${this.me.username}</span>
                    <button class="quiet" @click=${() => emit(this, 'log-out')}>Log out</button>
                </footer>
            </nav>
        `
    }

    renderSpace({ id, name, color }) {
        const drag = sortable(this, 'space', id)

        return html`
            <a
                href="#${id}"
                data-color=${color}
                aria-current=${id === this.current ? 'page' : 'false'}
                draggable="true"
                @dragstart=${drag.start}
                @dragover=${drag.over}
                @drop=${drag.drop}
            >
                <span class="dot"></span>${name}
            </a>
        `
    }

    renderForm() {
        return html`
            <form @submit=${this.add} @keydown=${(event) => event.key === 'Escape' && (this.adding = false)}>
                <input name="name" placeholder="Name of the space" required autocomplete="off" />
                <div class="choices">
                    ${colorNames.map(
                        (color) => html`
                            <button
                                type="button"
                                data-color=${color}
                                aria-label=${color}
                                aria-pressed=${color === this.color}
                                @click=${() => (this.color = color)}
                            >
                                <span class="dot"></span>
                            </button>
                        `,
                    )}
                </div>
                <button class="primary">Add space</button>
            </form>
        `
    }
}

customElements.define('space-menu', SpaceMenu)
