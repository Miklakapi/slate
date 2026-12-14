import { LitElement, html, css, repeat, live } from './lit-all.min.js'
import { byUser, change, day, emit, moved, sortable } from './html.js'
import { call } from './api.js'
import { controls } from './styles.js'
import './todo-history.js'

class TodoItem extends LitElement {
    static properties = {
        todo: { attribute: false },
        subtasks: { attribute: false },
        spaces: { attribute: false },
        users: { attribute: false },
        open: { type: Boolean, reflect: true },
        target: { attribute: false }, // The ID of the to-do to show.
        history: { state: true },
    }

    static styles = [
        controls,
        css`
            :host {
                display: block;
                border: 1px solid var(--line);
                border-radius: 9px;
                background: var(--card);
                transition: box-shadow 150ms;
            }

            :host([open]) {
                box-shadow: 0 8px 24px rgb(31 42 28 / 10%);
            }

            .row {
                display: flex;
                align-items: center;
                gap: 8px;
                padding: 1px 4px 1px 10px;
            }

            input[type='checkbox'] {
                flex: none;
                appearance: none;
                display: grid;
                place-content: center;
                width: 16px;
                height: 16px;
                min-height: 0;
                padding: 0;
                border: 2px solid var(--pale);
                border-radius: 50%;
                cursor: pointer;
            }

            input[type='checkbox']:checked {
                border-color: var(--accent);
                background: var(--accent);
            }

            input[type='checkbox']:checked::after {
                content: '✓';
                color: #fff;
                font-size: 11px;
            }

            .title {
                flex: 1;
                min-width: 0;
                padding: 3px 0;
                border: none;
                background: none;
                text-align: left;
                overflow-wrap: anywhere;
            }

            button.title:hover {
                background: none;
            }

            .done .title {
                color: var(--muted);
                text-decoration: line-through;
            }

            .count {
                color: var(--muted);
                font-size: 13px;
                white-space: nowrap;
            }

            .star {
                border: none;
                background: none;
                color: var(--muted);
                font-size: 15px;
                line-height: 1.4;
                padding: 2px 6px;
            }

            .star[aria-pressed='true'] {
                color: #e6a100;
            }

            .chevron {
                padding: 2px 8px;
            }

            .details {
                display: flex;
                flex-direction: column;
                gap: 6px;
                padding: 2px 10px 8px 34px;
            }

            textarea {
                min-height: 48px;
                field-sizing: content;
            }

            todo-item {
                border-radius: 7px;
            }

            form input {
                width: 100%;
            }

            footer {
                display: flex;
                flex-wrap: wrap;
                align-items: center;
                gap: 8px;
            }

            footer button,
            footer select {
                padding: 2px 8px;
                font-size: 12px;
            }

            .meta {
                flex: 1;
                min-width: 160px;
                color: var(--muted);
                font-size: 12px;
            }

            @media (max-width: 500px) {
                .details {
                    padding-left: 10px;
                }
            }
        `,
    ]

    constructor() {
        super()
        this.subtasks = []
        this.open = false
        this.history = false
        this.addEventListener('sort-todo', (event) => this.sort(event))
    }

    get path() {
        return `todos/${this.todo.id}`
    }

    willUpdate(changed) {
        if (changed.has('target') && [this.todo, ...this.subtasks].some((todo) => todo.id === this.target)) {
            this.reveal()
        }
    }

    updated(changed) {
        if (changed.has('target') && this.target === this.todo.id) {
            this.scrollIntoView({ block: 'nearest' })
        }
    }

    toggle() {
        if (this.open) {
            this.open = false
        } else {
            this.reveal()
        }
    }

    reveal() {
        this.open = true
        // Remembers when it was read.
        call('GET', this.path).catch(() => {})
    }

    tick(event) {
        const done = event.target.checked
        const left = this.subtasks.filter((child) => !child.done).length
        const save = () => change(this, 'PUT', `${this.path}/done`, { done })

        if (done && left) {
            // It stays unticked until the answer.
            event.target.checked = false
            emit(this, 'ask', { title: `${left} subtasks are not done. Tick them all?`, action: 'Tick all', confirm: save })
            return
        }
        save()
    }

    edit() {
        const title = this.renderRoot.querySelector('input.title').value.trim()
        const description = this.renderRoot.querySelector('textarea').value

        if (title) {
            change(this, 'PUT', this.path, { title, description })
        }
    }

    add(event) {
        event.preventDefault()
        change(this, 'POST', 'todos', { parentId: this.todo.id, title: new FormData(event.target).get('title') })
        event.target.reset()
    }

    move(event) {
        const spaceId = Number(event.target.value)
        if (spaceId) {
            change(this, 'PUT', `${this.path}/place`, { spaceId })
        }
        event.target.value = ''
    }

    askToDelete() {
        emit(this, 'ask', {
            title: `Delete “${this.todo.title}” for good?`,
            action: 'Delete',
            danger: true,
            confirm: () => change(this, 'DELETE', this.path),
        })
    }

    // Only the subtasks are sorted here, the item itself by the page.
    sort(event) {
        const ids = this.subtasks.map((child) => child.id)
        if (ids.includes(event.detail.from) && ids.includes(event.detail.to)) {
            event.stopPropagation()
            change(this, 'PUT', 'todos/order', { ids: moved(ids, event.detail.from, event.detail.to) })
        }
    }

    render() {
        const drag = sortable(this, 'todo', this.todo.id)

        return html`
            <div
                class="row ${this.todo.done ? 'done' : ''}"
                draggable=${this.open ? 'false' : 'true'}
                @dragstart=${drag.start}
                @dragover=${drag.over}
                @drop=${drag.drop}
            >
                <input type="checkbox" aria-label="Done" .checked=${live(!!this.todo.done)} @change=${this.tick} />
                ${this.renderTitle()} ${this.renderCount()}
                <button
                    class="star"
                    aria-label="Star"
                    aria-pressed=${this.todo.starred}
                    @click=${() => change(this, 'PUT', `${this.path}/star`, { starred: !this.todo.starred })}
                >
                    ${this.todo.starred ? '★' : '☆'}
                </button>
                <button class="quiet chevron" aria-label="Details" aria-expanded=${this.open} @click=${this.toggle}>${this.open ? '▴' : '▾'}</button>
            </div>
            ${this.open ? this.renderDetails() : ''}
        `
    }

    renderTitle() {
        if (!this.open) {
            return html`<button class="title" @click=${this.toggle}>${this.todo.title}</button>`
        }

        return html`
            <input class="title" aria-label="Title" .value=${this.todo.title} @change=${this.edit} />
        `
    }

    renderCount() {
        const done = this.subtasks.filter((child) => child.done).length
        const note = !this.open && this.todo.description ? '≡ ' : ''

        return html`<span class="count">${note}${this.subtasks.length ? `${done}/${this.subtasks.length}` : ''}</span>`
    }

    renderDetails() {
        return html`
            <div class="details">
                <textarea
                    aria-label="Description"
                    placeholder="Description"
                    .value=${this.todo.description}
                    @change=${this.edit}
                ></textarea>
                ${this.todo.parentId ? '' : this.renderSubtasks()}
                ${this.history ? this.renderVersions() : ''}
                <footer>
                    <span class="meta">${this.renderDates()}</span>
                    <button aria-pressed=${this.history} @click=${() => (this.history = !this.history)}>History</button>
                    ${this.renderMove()}
                    <button @click=${() => change(this, 'POST', `${this.path}/archive`)}>Archive</button>
                    <button class="danger" @click=${this.askToDelete}>Delete</button>
                </footer>
            </div>
        `
    }

    renderSubtasks() {
        return html`
            ${repeat(
                this.subtasks,
                (child) => child.id,
                (child) =>
                    html`<todo-item .todo=${child} .target=${this.target} .spaces=${this.spaces} .users=${this.users}></todo-item>`,
            )}
            <form @submit=${this.add}>
                <input name="title" placeholder="+ Add a subtask" required autocomplete="off" />
            </form>
        `
    }

    renderMove() {
        // A subtask moved to its own space leaves its parent.
        const targets = this.spaces.filter((space) => this.todo.parentId || space.id !== this.todo.spaceId)

        return targets.length
            ? html`
                  <select aria-label="Move" @change=${this.move}>
                      <option value="">Move to…</option>
                      ${targets.map((space) => html`<option value=${space.id}>${space.name}</option>`)}
                  </select>
              `
            : ''
    }

    renderDates() {
        const { created, createdBy, updated, updatedBy, done, doneBy } = this.todo

        return html`
            Created ${day(created)}${byUser(this.users, createdBy)}
            ${updated !== created ? html`· Edited ${day(updated)}${byUser(this.users, updatedBy)}` : ''}
            ${done ? html`· Done ${day(done)}${byUser(this.users, doneBy)}` : ''}
        `
    }

    renderVersions() {
        return html`
            <todo-history
                .todo=${this.todo}
                .users=${this.users}
                @restore-text=${({ detail }) => change(this, 'PUT', this.path, detail)}
            ></todo-history>
        `
    }
}

customElements.define('todo-item', TodoItem)
