import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change, moved } from './html.js'
import { colors, controls, glass } from './styles.js'
import './todo-item.js'

class SpacePage extends LitElement {
    static properties = {
        space: { attribute: false },
        spaces: { attribute: false },
        todos: { attribute: false },
        users: { attribute: false },
        target: { attribute: false },
    }

    static styles = [
        controls,
        glass,
        colors,
        css`
            header {
                position: sticky;
                z-index: 1;
                top: 0;
                display: flex;
                flex-direction: column;
                gap: 8px;
                padding: 10px;
            }

            h1 {
                display: flex;
                align-items: center;
                gap: 8px;
                margin: 0 2px;
                font-size: 17px;
                overflow-wrap: anywhere;
            }

            form {
                display: flex;
                gap: 8px;
            }

            input {
                flex: 1;
                min-width: 0;
            }

            section {
                display: flex;
                flex-direction: column;
                gap: 3px;
                margin-top: 8px;
            }

            h2 {
                display: flex;
                align-items: center;
                justify-content: space-between;
                margin: 4px 4px 2px;
                color: var(--muted);
                font-size: 13px;
                font-weight: 600;
            }

            p {
                margin: 48px 0;
                color: var(--muted);
                text-align: center;
            }
        `,
    ]

    constructor() {
        super()
        this.addEventListener('sort-todo', ({ detail }) => this.sort(detail))
    }

    add(event) {
        event.preventDefault()
        const title = new FormData(event.target).get('title')
        change(this, 'POST', 'todos', { spaceId: this.space.id, title })
        event.target.reset()
    }

    sort({ from, to }) {
        const ids = this.todos.filter((todo) => !todo.parentId).map((todo) => todo.id)
        if (ids.includes(from)) {
            change(this, 'PUT', 'todos/order', { ids: moved(ids, from, to) })
        }
    }

    render() {
        const top = this.todos.filter((todo) => !todo.parentId)
        const open = top.filter((todo) => !todo.done)
        const done = top.filter((todo) => todo.done)

        return html`
            <header class="glass" data-color=${this.space.color}>
                <h1><span class="dot"></span>${this.space.name}</h1>
                <form @submit=${this.add}>
                    <input name="title" placeholder="Add a to-do" required autocomplete="off" />
                    <button class="primary">Add</button>
                </form>
            </header>
            <section>${this.renderTodos(open)}</section>
            ${done.length ? this.renderDone(done) : ''}
            ${top.length ? '' : html`<p>Wipe it clean.</p>`}
        `
    }

    renderDone(done) {
        return html`
            <section>
                <h2>
                    Done (${done.length})
                    <button title="Move the done to-dos to the archive" @click=${() => change(this, 'POST', `spaces/${this.space.id}/wipe`)}>
                        Wipe
                    </button>
                </h2>
                ${this.renderTodos(done)}
            </section>
        `
    }

    renderTodos(todos) {
        return repeat(
            todos,
            (todo) => todo.id,
            (todo) => html`
                <todo-item
                    .todo=${todo}
                    .target=${this.target}
                    .subtasks=${this.todos.filter((child) => child.parentId === todo.id)}
                    .spaces=${this.spaces}
                    .users=${this.users}
                ></todo-item>
            `,
        )
    }
}

customElements.define('space-page', SpacePage)
