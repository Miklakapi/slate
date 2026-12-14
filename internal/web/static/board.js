import { LitElement, html, css } from './lit-all.min.js'
import { call } from './api.js'
import { moved } from './html.js'
import { controls, glass } from './styles.js'
import './confirm-dialog.js'
import './space-menu.js'
import './space-page.js'

// The space in the address after "#".
const routeSpace = () => Number(location.hash.slice(1))

// The board keeps what the server has, and sends what the user changes.
class SlateBoard extends LitElement {
    static properties = {
        me: { attribute: false },
        spaces: { state: true },
        users: { state: true },
        todos: { state: true },
        current: { state: true },
        error: { state: true },
        menuOpen: { state: true },
    }

    static styles = [
        controls,
        glass,
        css`
            :host {
                display: grid;
                grid-template-columns: 240px minmax(0, 1fr);
                gap: 12px;
                height: 100dvh;
                box-sizing: border-box;
                padding: 12px;
            }

            space-menu {
                overflow: auto;
            }

            main {
                min-width: 0;
                overflow: auto;
            }

            .content {
                max-width: 760px;
                margin: 0 auto;
            }

            .error {
                margin-bottom: 12px;
                padding: 10px 16px;
                color: var(--danger);
            }

            /* The dialog must not take a row of the grid. */
            confirm-dialog {
                position: absolute;
            }

            .menu,
            .shade {
                display: none;
            }

            @media (max-width: 800px) {
                :host {
                    grid-template-columns: minmax(0, 1fr);
                    padding: 8px;
                }

                space-menu {
                    position: fixed;
                    z-index: 3;
                    inset: 8px auto 8px 8px;
                    width: 260px;
                    transform: translateX(-110%);
                    visibility: hidden;
                    transition:
                        transform 200ms,
                        visibility 200ms;
                }

                space-menu.open {
                    transform: none;
                    visibility: visible;
                }

                .shade {
                    position: fixed;
                    z-index: 2;
                    inset: 0;
                    background: rgb(31 42 28 / 25%);
                }

                .shade.open {
                    display: block;
                }

                .menu {
                    display: inline-block;
                    margin-bottom: 8px;
                }
            }
        `,
    ]

    constructor() {
        super()
        this.spaces = null
        this.users = []
        this.todos = []
        this.current = routeSpace()
        this.error = ''
        this.menuOpen = false
        this.navigate = () => {
            this.current = routeSpace()
            this.menuOpen = false
            this.load()
        }

        this.addEventListener('save', ({ detail }) => this.send(detail))
        this.addEventListener('sort-space', ({ detail }) => this.sortSpaces(detail))
        this.addEventListener('ask', ({ detail }) => this.renderRoot.querySelector('confirm-dialog').open(detail))
    }

    connectedCallback() {
        super.connectedCallback()
        window.addEventListener('hashchange', this.navigate)
        this.listen()
    }

    disconnectedCallback() {
        window.removeEventListener('hashchange', this.navigate)
        this.events?.close()
        clearTimeout(this.retry)
        super.disconnectedCallback()
    }

    // listen loads again whenever the server says that something changed, also by others.
    listen() {
        this.events = new EventSource('api/events')
        this.events.onopen = () => this.load()
        this.events.onmessage = () => this.load()
        this.events.onerror = () => {
            // The browser retries a broken connection by itself, but not a refused one.
            if (this.events.readyState === EventSource.CLOSED) {
                this.retry = setTimeout(async () => {
                    await this.load() // Renews the access token.
                    if (this.isConnected) {
                        this.listen()
                    }
                }, 2000)
            }
        }
    }

    async load() {
        // An older answer must not overwrite a newer one.
        const loading = (this.loading = (this.loading ?? 0) + 1)

        try {
            const [spaces, users] = await Promise.all([call('GET', 'spaces'), call('GET', 'users')])
            const space = spaces.find((space) => space.id === this.current) ?? spaces[0]
            const todos = space ? await call('GET', `spaces/${space.id}/todos`) : []

            if (loading === this.loading) {
                Object.assign(this, { spaces, users, todos, current: space?.id ?? 0 })
            }
        } catch (error) {
            this.fail('Cannot load', error)
        }
    }

    async send({ method, path, body }) {
        try {
            const answer = await call(method, path, body)
            this.error = ''

            // A new space is opened at once.
            if (method === 'POST' && path === 'spaces') {
                location.hash = answer.id
                return
            }
        } catch (error) {
            this.fail('Not saved', error)
        }

        await this.load()
    }

    fail(what, error) {
        if (error.status === 401) {
            this.dispatchEvent(new CustomEvent('session-lost'))
            return
        }
        this.error = `${what}: ${error.message}`
    }

    sortSpaces({ from, to }) {
        const ids = this.spaces.map((space) => space.id)
        this.send({ method: 'PUT', path: 'spaces/order', body: { ids: moved(ids, from, to) } })
    }

    render() {
        if (!this.spaces) {
            return html`<main>${this.renderError()}</main>`
        }

        const space = this.spaces.find((space) => space.id === this.current)

        return html`
            <space-menu
                class=${this.menuOpen ? 'open' : ''}
                .spaces=${this.spaces}
                .current=${this.current}
                .me=${this.me}
            ></space-menu>
            <div class="shade ${this.menuOpen ? 'open' : ''}" @click=${() => (this.menuOpen = false)}></div>
            <main>
                <div class="content">
                    <button class="menu" @click=${() => (this.menuOpen = true)}>☰ Spaces</button>
                    ${this.renderError()}
                    ${space
                        ? html`<space-page .space=${space} .spaces=${this.spaces} .todos=${this.todos} .users=${this.users}></space-page>`
                        : html`<p>Create your first space in the menu.</p>`}
                </div>
            </main>
            <confirm-dialog></confirm-dialog>
        `
    }

    renderError() {
        return this.error ? html`<div class="glass error" role="alert">${this.error}</div>` : ''
    }
}

customElements.define('slate-board', SlateBoard)
