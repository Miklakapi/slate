import { LitElement, html, css } from './lit-all.min.js'
import { call, request } from './api.js'
import { styleTag } from './styles.js'
import './auth-form.js'
import './board.js'

styleTag(
    'slate-app',
    css`
    & > p {
        margin: 40vh 24px;
        text-align: center;
        color: var(--muted);
    }
    `,
)

class SlateApp extends LitElement {
    static properties = {
        screen: { state: true },
        me: { state: true },
        error: { state: true },
    }

    constructor() {
        super()
        this.screen = ''
        this.me = null
        this.error = ''
    }

    // The password forms have to stay out of any shadow root, so this one has none either.
    createRenderRoot() {
        return this
    }

    connectedCallback() {
        super.connectedCallback()
        this.load()
    }

    // load finds out which screen the visitor should see.
    async load() {
        this.error = ''
        try {
            const { ready } = await call('GET', 'account')
            if (!ready) {
                this.screen = 'setup'
                return
            }

            const response = await request('api/me')
            if (response.status === 401) {
                this.screen = 'login'
                return
            }
            if (!response.ok) {
                throw new Error(await response.text())
            }

            this.me = await response.json()
            this.screen = this.me.temporary ? 'change' : 'board'
        } catch (error) {
            this.error = `Cannot reach Slate: ${error.message}`
        }
    }

    async logOut() {
        await fetch('api/logout', { method: 'POST' })
        this.load()
    }

    render() {
        if (this.error) {
            return html`<p>${this.error} <button @click=${this.load}>Retry</button></p>`
        }

        if (this.screen === 'board') {
            return html`<slate-board .me=${this.me} @log-out=${this.logOut} @session-lost=${this.load}></slate-board>`
        }

        return this.screen ? html`<auth-form mode=${this.screen} @entered=${this.load}></auth-form>` : html`<p>Loading…</p>`
    }
}

customElements.define('slate-app', SlateApp)
