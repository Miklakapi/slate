import { LitElement, html, css, repeat } from './lit-all.min.js'
import { Reorder } from './drag.js'
import { CollapseAll, collapseStyles } from './collapse.js'
import { change } from './html.js'
import { colors, controls, glass, wide } from './styles.js'
import './column-grid.js'
import './todo-item.js'

class SpacePage extends LitElement {
    static properties = {
        space: { attribute: false },
        spaces: { attribute: false },
        todos: { attribute: false },
        target: { attribute: false },
    }

    static styles = [
        controls,
        glass,
        colors,
        wide,
        collapseStyles,
        css`
            h2 {
                display: flex;
                align-items: center;
                gap: 10px;
                margin: 16px 4px 0;
                color: var(--muted);
                font-size: 13px;
            }

            h2 button {
                padding: 1px 10px;
                font-size: 12px;
            }
        `,
    ]

    constructor() {
        super()
        this.reorder = new Reorder(this, 'todos/order')
        this.collapse = new CollapseAll(this, 'todo-item')
    }

    willUpdate(changed) {
        if (changed.has('todos')) {
            this.reorder.forget()
        }
    }

    add(event) {
        event.preventDefault()
        const title = new FormData(event.target).get('title')
        change(this, 'POST', 'todos', { spaceId: this.space.id, title })
        event.target.reset()
    }

    render() {
        const top = this.reorder.arrange(this.todos.filter((todo) => !todo.parentId))
        const open = top.filter((todo) => !todo.done)
        const done = top.filter((todo) => todo.done)

        return html`
            <header class="glass" data-color=${this.space.color}>
                <h1><span class="dot"></span>${this.space.name}${this.collapse.button()}</h1>
                <form @submit=${this.add}>
                    <input name="title" placeholder="Add a to-do" required autocomplete="off" />
                    <button class="primary">Add</button>
                </form>
            </header>
            <column-grid>${this.renderTodos(open)}</column-grid>
            ${done.length ? this.renderDone(done) : ''}
            ${top.length ? '' : html`<p>Wipe it clean.</p>`}
        `
    }

    renderDone(done) {
        return html`
            <h2>
                Done (${done.length})
                <button title="Move the done to-dos to the archive" @click=${() => change(this, 'POST', `spaces/${this.space.id}/wipe`)}>
                    Wipe
                </button>
            </h2>
            <column-grid>${this.renderTodos(done)}</column-grid>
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
                ></todo-item>
            `,
        )
    }
}

customElements.define('space-page', SpacePage)
