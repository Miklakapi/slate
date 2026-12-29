import { html, css } from './lit-all.min.js'
import * as icons from './icons.js'

// Closes all open to-dos of a page at once, by its button or by Escape.
export class CollapseAll {
    constructor(host, items) {
        this.host = host
        this.items = items // The tag of the to-dos.
        this.anyOpen = false
        this.escape = (event) => {
            if (event.key === 'Escape' && !taken(event)) {
                this.run()
            }
        }
        host.addController(this)
        host.addEventListener('open-change', () => host.requestUpdate())
    }

    hostConnected() {
        window.addEventListener('keydown', this.escape)
    }

    hostDisconnected() {
        window.removeEventListener('keydown', this.escape)
    }

    // An open to-do can also leave the page, without saying that it has closed.
    hostUpdated() {
        const anyOpen = this.open.length > 0
        if (anyOpen !== this.anyOpen) {
            this.anyOpen = anyOpen
            this.host.requestUpdate()
        }
    }

    get open() {
        return this.host.renderRoot.querySelectorAll(`${this.items}[open]`)
    }

    run() {
        this.open.forEach((item) => (item.open = false))
    }

    button() {
        return html`
            <button
                class="quiet collapse ${this.anyOpen ? '' : 'idle'}"
                title="Collapse all (Esc)"
                aria-label="Collapse all"
                @click=${() => this.run()}
            >
                ${icons.collapse}
            </button>
        `
    }
}

// Something else has a use for this Escape: a field, a dialog or a search to clear.
function taken(event) {
    const path = event.composedPath()
    return event.defaultPrevented || (path[0].type === 'search' && path[0].value) || path.some((element) => element.localName === 'dialog')
}

export const collapseStyles = css`
    /* It keeps its place when hidden, so the header does not jump. */
    .collapse {
        display: grid;
        place-items: center;
        padding: 2px 6px;
    }

    .collapse.idle {
        visibility: hidden;
    }
`
