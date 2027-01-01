import { LitElement, html, css } from './lit-all.min.js'
import { call } from './api.js'
import { fittingPageSize } from './page-size.js'
import { controls, glass, styleTag } from './styles.js'
import './archive-page.js'
import './confirm-dialog.js'
import './dashboard-page.js'
import './settings-page.js'
import './space-menu.js'
import './space-page.js'

// The address after "#": nothing or dashboard, archive, settings, a space, or a space/to-do.
function currentRoute() {
    const [page, todo] = location.hash.slice(1).split('/')
    return { page: page || 'dashboard', todo: Number(todo) || 0 }
}

// Where the data of a page comes from. Any other page is the ID of a space.
const sources = {
    dashboard: () => 'dashboard',
    archive: (filter) => `archive?${new URLSearchParams(filter)}`,
    settings: () => null,
}

styleTag(
    'slate-app slate-board',
    controls,
    glass,
    css`
    & {
        /* The home bar of a phone must not cover the bottom. */
        --bottom: max(8px, env(safe-area-inset-bottom));
        display: grid;
        grid-template-columns: 200px minmax(0, 1fr);
        gap: 8px;
        height: 100dvh;
        box-sizing: border-box;
        padding: 8px 8px var(--bottom);
    }

    space-menu {
        overflow: auto;
    }

    main {
        min-width: 0;
        overflow: auto;
    }

    .content {
        margin: 0 auto;
    }

    main > .error,
    .content > .error {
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
        & {
            grid-template-columns: minmax(0, 1fr);
        }

        space-menu {
            position: fixed;
            z-index: 3;
            inset: 8px auto var(--bottom) 8px;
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
)

// The board keeps what the server has, and sends what the user changes.
class SlateBoard extends LitElement {
    static properties = {
        me: { attribute: false },
        spaces: { state: true },
        users: { state: true },
        view: { state: true }, // The route on the screen, with its data.
        filter: { state: true }, // What the archive shows.
        error: { state: true },
        menuOpen: { state: true },
    }

    constructor() {
        super()
        this.spaces = null
        this.users = []
        this.view = null
        this.filter = { search: '', space: 0, page: 1, size: fittingPageSize() }
        this.route = currentRoute()
        this.error = ''
        this.menuOpen = false
        this.navigate = () => {
            this.route = currentRoute()
            this.menuOpen = false
            this.load()
        }
        // A window is resized in many small steps, only the last one counts.
        this.resize = () => {
            clearTimeout(this.resizing)
            this.resizing = setTimeout(() => this.fitPage(), 200)
        }

        this.addEventListener('save', ({ detail }) => this.send(detail))
        this.addEventListener('filter', ({ detail }) => {
            this.filter = { ...this.filter, ...detail }
            this.load()
        })
        this.addEventListener('ask', ({ detail }) => this.renderRoot.querySelector('confirm-dialog').open(detail))
    }

    // The password forms have to stay out of any shadow root, so this one has none either.
    createRenderRoot() {
        return this
    }

    connectedCallback() {
        super.connectedCallback()
        window.addEventListener('hashchange', this.navigate)
        window.addEventListener('resize', this.resize)
        this.listen()
    }

    disconnectedCallback() {
        window.removeEventListener('hashchange', this.navigate)
        window.removeEventListener('resize', this.resize)
        clearTimeout(this.resizing)
        this.events?.close()
        clearTimeout(this.retry)
        super.disconnectedCallback()
    }

    // The page of the archive changes its size, but keeps showing its first to-do.
    fitPage() {
        const size = fittingPageSize()
        if (size === this.filter.size) {
            return
        }

        const first = (this.filter.page - 1) * this.filter.size
        this.filter = { ...this.filter, size, page: Math.floor(first / size) + 1 }
        if (this.route.page === 'archive') {
            this.load()
        }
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
            const [spaces, users] = await Promise.all([call('GET', 'spaces'), this.me.admin ? call('GET', 'users') : []])

            // A space that is gone leads to the dashboard.
            const known = this.route.page in sources || spaces.some((space) => String(space.id) === this.route.page)
            const route = known ? this.route : { page: 'dashboard', todo: 0 }
            const source = route.page in sources ? sources[route.page](this.filter) : `spaces/${route.page}/todos`
            const data = source && (await call('GET', source))

            if (loading === this.loading) {
                Object.assign(this, { spaces, users, view: { ...route, data } })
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

    render() {
        if (!this.view) {
            return html`<main>${this.renderError()}</main>`
        }

        return html`
            <space-menu
                class=${this.menuOpen ? 'open' : ''}
                .spaces=${this.spaces}
                .current=${this.view.page}
                .me=${this.me}
            ></space-menu>
            <div class="shade ${this.menuOpen ? 'open' : ''}" @click=${() => (this.menuOpen = false)}></div>
            <main>
                <div class="content">
                    <button class="menu" @click=${() => (this.menuOpen = true)}>☰ Spaces</button>
                    ${this.renderError()} ${this.renderPage()}
                </div>
            </main>
            <confirm-dialog></confirm-dialog>
        `
    }

    renderPage() {
        const { page, todo, data } = this.view

        if (page === 'dashboard') {
            return html`<dashboard-page .spaces=${this.spaces} .dashboard=${data}></dashboard-page>`
        }
        if (page === 'archive') {
            return html`<archive-page .spaces=${this.spaces} .filter=${this.filter} .archive=${data}></archive-page>`
        }
        if (page === 'settings') {
            return html`<settings-page .me=${this.me} .spaces=${this.spaces} .users=${this.users}></settings-page>`
        }

        return html`
            <space-page
                .space=${this.spaces.find((space) => String(space.id) === page)}
                .spaces=${this.spaces}
                .todos=${data}
                .target=${todo}
            ></space-page>
        `
    }

    renderError() {
        return this.error ? html`<div class="glass error" role="alert">${this.error}</div>` : ''
    }
}

customElements.define('slate-board', SlateBoard)
