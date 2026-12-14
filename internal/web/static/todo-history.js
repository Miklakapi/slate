import { LitElement, html, css } from './lit-all.min.js'
import { call } from './api.js'
import { byUser, day } from './html.js'
import { controls } from './styles.js'

// The previous texts of a to-do, read when asked for.
class TodoHistory extends LitElement {
    static properties = {
        todo: { attribute: false },
        users: { attribute: false },
        versions: { state: true },
    }

    static styles = [
        controls,
        css`
            article {
                display: flex;
                gap: 8px;
                align-items: flex-start;
                padding: 6px 0;
                border-top: 1px solid var(--line);
                font-size: 12px;
            }

            div {
                flex: 1;
                min-width: 0;
                overflow-wrap: anywhere;
                white-space: pre-wrap;
            }

            small,
            p {
                color: var(--muted);
            }

            p {
                margin: 0;
                font-size: 12px;
            }

            button {
                padding: 2px 8px;
                font-size: 12px;
            }
        `,
    ]

    constructor() {
        super()
        this.versions = null
    }

    // An edit made while it is open has to show up.
    willUpdate(changed) {
        if (changed.has('todo') && changed.get('todo')?.updated !== this.todo.updated) {
            this.load()
        }
    }

    async load() {
        this.versions = await call('GET', `todos/${this.todo.id}/versions`).catch(() => null)
    }

    restore({ title, description }) {
        this.dispatchEvent(new CustomEvent('restore-text', { detail: { title, description } }))
    }

    render() {
        if (!this.versions) {
            return ''
        }

        if (!this.versions.length) {
            return html`<p>No earlier versions.</p>`
        }

        return this.versions.map(
            (version) => html`
                <article>
                    <div><b>${version.title}</b> <small>until ${day(version.replaced)}${byUser(this.users, version.replacedBy)}</small>
${version.description}</div>
                    ${this.todo.archived ? '' : html`<button @click=${() => this.restore(version)}>Restore</button>`}
                </article>
            `,
        )
    }
}

customElements.define('todo-history', TodoHistory)
