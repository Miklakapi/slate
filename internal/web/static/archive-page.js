import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change, emit } from './html.js'
import { colors, controls, glass, page } from './styles.js'

class ArchivePage extends LitElement {
    static properties = {
        spaces: { attribute: false },
        todos: { attribute: false },
        search: { state: true },
        opened: { state: true },
    }

    static styles = [
        controls,
        glass,
        colors,
        page,
        css`
            .card {
                display: block;
            }

            .details {
                display: flex;
                flex-direction: column;
                gap: 6px;
                padding: 4px 6px 6px 18px;
                overflow-wrap: anywhere;
            }

            .description {
                white-space: pre-wrap;
            }

            .details footer {
                display: flex;
                gap: 8px;
                justify-content: flex-end;
            }
        `,
    ]

    constructor() {
        super()
        this.search = ''
        this.opened = 0
    }

    open(id) {
        this.opened = this.opened === id ? 0 : id
    }

    askToDelete(todo) {
        emit(this, 'ask', {
            title: `Delete “${todo.title}” for good?`,
            action: 'Delete',
            danger: true,
            confirm: () => change(this, 'DELETE', `todos/${todo.id}`),
        })
    }

    childrenOf(id) {
        return this.todos.filter((todo) => todo.parentId === id)
    }

    matches(todo) {
        const wanted = this.search.toLowerCase()
        return [todo, ...this.childrenOf(todo.id)].some(({ title, description }) =>
            `${title} ${description}`.toLowerCase().includes(wanted),
        )
    }

    render() {
        // A child is listed by itself only when its parent is not in the archive.
        const archived = new Set(this.todos.map((todo) => todo.id))
        const top = this.todos.filter((todo) => !archived.has(todo.parentId) && this.matches(todo))

        return html`
            <header class="glass">
                <h1>Archive</h1>
                <input type="search" placeholder="Search" aria-label="Search" @input=${(event) => (this.search = event.target.value)} />
            </header>
            <section>
                ${repeat(
                    top,
                    (todo) => todo.id,
                    (todo) => this.renderTodo(todo),
                )}
            </section>
            ${top.length ? '' : html`<p class="empty">Nothing here.</p>`}
        `
    }

    renderTodo(todo) {
        const space = this.spaces.find((space) => space.id === todo.spaceId)

        return html`
            <div class="card" data-color=${space?.color}>
                <div class="row">
                    <span class="dot"></span>
                    <button class="title ${todo.done ? 'done' : ''}" aria-expanded=${this.opened === todo.id} @click=${() => this.open(todo.id)}>
                        ${todo.title}
                    </button>
                    <span class="context">${space?.name}${todo.parentTitle ? ` · ${todo.parentTitle}` : ''}</span>
                </div>
                ${this.opened === todo.id ? this.renderDetails(todo) : ''}
            </div>
        `
    }

    renderDetails(todo) {
        const children = this.childrenOf(todo.id)

        return html`
            <div class="details">${todo.description ? html`<div class="description">${todo.description}</div>` : ''}${children.map(
                    (child) => html`<div>${child.done ? '✓' : '○'} ${child.title}</div>`,
                )}
                <footer>
                    <button @click=${() => change(this, 'POST', `todos/${todo.id}/restore`)}>Restore</button>
                    <button class="danger" @click=${() => this.askToDelete(todo)}>Delete</button>
                </footer>
            </div>
        `
    }
}

customElements.define('archive-page', ArchivePage)
