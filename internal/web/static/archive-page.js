import { LitElement, html, css, repeat } from './lit-all.min.js'
import { CollapseAll, collapseStyles } from './collapse.js'
import { emit } from './html.js'
import { colors, controls, glass, wide } from './styles.js'
import './archived-item.js'
import './column-grid.js'

class ArchivePage extends LitElement {
    static properties = {
        spaces: { attribute: false },
        archive: { attribute: false }, // One page of it.
        filter: { attribute: false },
    }

    static styles = [
        controls,
        glass,
        colors,
        wide,
        collapseStyles,
        css`
            input {
                min-width: 200px;
            }

            .spaces {
                display: flex;
                flex-wrap: wrap;
                gap: 4px;
            }

            .spaces button {
                display: flex;
                align-items: center;
                gap: 6px;
            }

            .spaces button[aria-pressed='true'] {
                border-color: var(--accent);
                background: #fff;
                font-weight: 600;
            }

            footer {
                display: flex;
                align-items: center;
                justify-content: center;
                gap: 12px;
                margin: 16px 0;
                color: var(--muted);
            }

            button:disabled {
                cursor: default;
                opacity: 0.4;
            }
        `,
    ]

    constructor() {
        super()
        this.collapse = new CollapseAll(this, 'archived-item')
    }

    // Another search or space starts from its first page.
    narrow(changes) {
        emit(this, 'filter', { page: 1, ...changes })
    }

    childrenOf(id) {
        return this.archive.todos.filter((todo) => todo.parentId === id)
    }

    render() {
        // A subtask is an entry of its own only when its parent is not in the archive.
        const listed = new Set(this.archive.todos.map((todo) => todo.id))
        const entries = this.archive.todos.filter((todo) => !listed.has(todo.parentId))

        return html`
            <header class="glass">
                <h1>Archive${this.collapse.button()}</h1>
                <input
                    type="search"
                    placeholder="Search"
                    aria-label="Search"
                    .value=${this.filter.search}
                    @input=${(event) => this.narrow({ search: event.target.value })}
                />
                <div class="spaces">${this.renderSpace({ id: 0, name: 'All' })} ${this.spaces.map((space) => this.renderSpace(space))}</div>
            </header>
            <column-grid>${repeat(
                entries,
                (todo) => todo.id,
                (todo) => html`
                    <archived-item
                        .todo=${todo}
                        .subtasks=${this.childrenOf(todo.id)}
                        .space=${this.spaces.find((space) => space.id === todo.spaceId)}
                    ></archived-item>
                `,
            )}</column-grid>
            ${entries.length ? '' : html`<p>Nothing here.</p>`} ${this.archive.pages > 1 ? this.renderPages() : ''}
        `
    }

    renderSpace({ id, name, color }) {
        return html`
            <button data-color=${color} aria-pressed=${this.filter.space === id} @click=${() => this.narrow({ space: id })}>
                ${color ? html`<span class="dot"></span>` : ''}${name}
            </button>
        `
    }

    renderPages() {
        const { page, pages } = this.archive
        const go = (to) => emit(this, 'filter', { page: to })

        return html`
            <footer>
                <button ?disabled=${page === 1} @click=${() => go(page - 1)}>‹ Newer</button>
                <span>${page} / ${pages}</span>
                <button ?disabled=${page === pages} @click=${() => go(page + 1)}>Older ›</button>
            </footer>
        `
    }
}

customElements.define('archive-page', ArchivePage)
