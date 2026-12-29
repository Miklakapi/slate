import { LitElement, html, css, repeat } from './lit-all.min.js'
import { carry, Reorder } from './drag.js'
import { change, emit } from './html.js'
import { colorNames, colors, controls, glass } from './styles.js'
import './color-picker.js'
import './column-grid.js'
import * as icons from './icons.js'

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

            /* Only the spaces scroll, everything around them stays in sight. */
            nav > * {
                flex: none;
            }

            .spaces {
                flex: 0 1 auto;
                min-height: 60px;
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
                padding: 5px 10px;
                border-radius: 8px;
                color: inherit;
                text-decoration: none;
                overflow-wrap: anywhere;
            }

            a:hover {
                background: rgb(255 255 255 / 60%);
            }

            /* Where it will land. */
            a[carried] {
                outline: 1px dashed var(--accent);
                outline-offset: -1px;
                opacity: 0.45;
            }

            /* The handle shows up in the place of the number. */
            .end {
                display: grid;
                align-items: center;
                justify-items: end;
                margin-left: auto;
            }

            .end > * {
                grid-area: 1 / 1;
            }

            .left {
                color: var(--muted);
                font-size: 12px;
                font-weight: 400;
            }

            @media (hover: hover) {
                a:hover .left {
                    visibility: hidden;
                }
            }

            .grip {
                display: flex;
                color: var(--muted);
                opacity: 0;
                cursor: grab;
                touch-action: none;
            }

            a:hover .grip {
                opacity: 0.45;
            }

            a .grip:hover {
                opacity: 1;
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

                /* There is no hover to show it, so it stands beside the number. */
                .end {
                    display: flex;
                    gap: 8px;
                }

                .grip {
                    opacity: 0.45;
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
        this.reorder = new Reorder(this, 'spaces/order')
    }

    willUpdate(changed) {
        if (changed.has('spaces')) {
            this.reorder.forget()
        }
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
                <div class="spaces">
                    <column-grid list>${repeat(
                        this.reorder.arrange(this.spaces),
                        (space) => space.id,
                        (space) => this.renderSpace(space),
                    )}</column-grid>
                </div>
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

    renderSpace({ id, name, color, left }) {
        const hold = (event) => carry(event, event.currentTarget.closest('a'), name)

        return html`
            <a
                href="#${id}"
                draggable="false"
                .key=${id}
                data-space=${id}
                data-color=${color}
                aria-current=${String(id) === this.current ? 'page' : 'false'}
            >
                <span class="dot"></span>${name}
                <span class="end">
                    <span class="left">${left || ''}</span>
                    <span class="grip" title="Drag to move" @pointerdown=${hold} @click=${(event) => event.preventDefault()}>${icons.grip}</span>
                </span>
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
