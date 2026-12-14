import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change, emit, sortable } from './html.js'
import { colorNames, colors, controls, glass } from './styles.js'
import './color-picker.js'

class SpaceMenu extends LitElement {
    static properties = {
        spaces: { attribute: false },
        current: {}, // The page or the ID of the space.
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
                gap: 2px;
                width: 100%;
                padding: 8px;
                box-sizing: border-box;
                overflow: auto;
            }

            .brand {
                display: flex;
                align-items: center;
                gap: 8px;
                padding: 2px 8px 10px;
                font-size: 17px;
                font-weight: 700;
            }

            a {
                display: flex;
                align-items: center;
                gap: 8px;
                padding: 4px 10px;
                border-radius: 8px;
                color: inherit;
                text-decoration: none;
                overflow-wrap: anywhere;
            }

            a:hover {
                background: rgb(255 255 255 / 60%);
            }

            /* A to-do carried over it would move here. */
            a.over {
                background: var(--pale);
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

            .dot {
                display: inline-block;
            }

            @media (pointer: coarse) {
                a {
                    padding: 9px 10px;
                }
            }

            .pages {
                display: flex;
                flex-direction: column;
                gap: 2px;
                margin-top: auto;
            }

            .glyph {
                width: 10px;
                color: var(--muted);
                text-align: center;
            }

            footer {
                display: flex;
                align-items: center;
                justify-content: space-between;
                padding: 8px 4px 0;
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
                <div class="brand"><img src="logo.svg" alt="" width="22" height="22" /> Slate</div>
                ${this.renderPage('dashboard', '⌂', 'Dashboard')}
                ${repeat(
                    this.spaces,
                    (space) => space.id,
                    (space) => this.renderSpace(space),
                )}
                ${this.adding ? this.renderForm() : html`<button class="quiet" @click=${this.showForm}>+ New space</button>`}
                <div class="pages">
                    ${this.renderPage('archive', '▤', 'Archive')} ${this.renderPage('settings', '⚙', 'Settings')}
                </div>
                <footer>
                    <span>${this.me.username}</span>
                    <button class="quiet" @click=${() => emit(this, 'log-out')}>Log out</button>
                </footer>
            </nav>
        `
    }

    renderPage(page, glyph, label) {
        return html`
            <a href="#${page}" aria-current=${this.current === page ? 'page' : 'false'}>
                <span class="glyph">${glyph}</span>${label}
            </a>
        `
    }

    renderSpace({ id, name, color }) {
        const drag = sortable(this, 'space', id)

        return html`
            <a
                href="#${id}"
                data-space=${id}
                data-color=${color}
                aria-current=${String(id) === this.current ? 'page' : 'false'}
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
                <color-picker .value=${this.color} @pick=${({ detail }) => (this.color = detail)}></color-picker>
                <button class="primary">Add space</button>
            </form>
        `
    }
}

customElements.define('space-menu', SpaceMenu)
