import { LitElement, html, css, repeat, live } from './lit-all.min.js'
import { carry, Reorder } from './drag.js'
import { change, emit } from './html.js'
import { card } from './card.js'
import * as icons from './icons.js'
import { controls } from './styles.js'
import './column-grid.js'
import './editable-text.js'

class TodoItem extends LitElement {
    static properties = {
        todo: { attribute: false },
        subtasks: { attribute: false },
        spaces: { attribute: false },
        target: { attribute: false }, // The ID of the to-do to show.
        open: { type: Boolean, reflect: true },
        child: { type: Boolean, reflect: true },
    }

    static styles = [
        controls,
        card,
        css`
            /* Where it will land. */
            :host([carried]) {
                border: 1px dashed var(--accent);
                opacity: 0.45;
            }

            .row button.grip:not(.title) {
                display: grid;
                flex: none;
                place-items: center;
                align-self: stretch;
                margin-right: -5px;
                padding: 0 3px;
                border: none;
                background: none;
                color: var(--muted);
                opacity: 0.45;
                cursor: grab;
                touch-action: none;
            }

            .row .grip:hover {
                opacity: 1;
            }

            /* The title stays where it was when it becomes editable. */
            editable-text.title {
                margin-left: -7px;
            }

            .add input {
                width: 100%;
                padding: 3px 6px;
                border-color: transparent;
                background: none;
                font-size: 13px;
            }

            .add input:focus {
                border-color: var(--pale);
                background: #fff;
            }

            .add {
                margin-left: -7px;
            }

            column-grid:not(:empty) + .add {
                border-top: 1px solid var(--line);
                padding-top: 2px;
            }

            /* Dragging to the menu moves a to-do, fingers get a list instead. */
            select {
                display: none;
            }

            @media (pointer: coarse) {
                select {
                    display: block;
                    margin-right: auto;
                }
            }
        `,
    ]

    constructor() {
        super()
        this.subtasks = []
        this.open = false
        this.child = false
        this.reorder = new Reorder(this, 'todos/order')
    }

    get key() {
        return this.todo.id
    }

    get path() {
        return `todos/${this.todo.id}`
    }

    willUpdate(changed) {
        if (changed.has('subtasks')) {
            this.reorder.forget()
        }
        if (changed.has('target') && [this.todo, ...this.subtasks].some((todo) => todo.id === this.target)) {
            this.reveal()
        }
    }

    updated(changed) {
        if (changed.has('open')) {
            emit(this, 'open-change')
        }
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
    }

    tick(event) {
        const done = event.target.checked
        const left = this.subtasks.filter((child) => !child.done).length
        const save = () => change(this, 'PUT', `${this.path}/done`, { done })

        if (done && left) {
            // It stays unticked until the answer.
            event.target.checked = false
            const title = left === 1 ? '1 subtask is not done. Tick it too?' : `${left} subtasks are not done. Tick them all?`
            emit(this, 'ask', { title, action: 'Tick all', confirm: save })
            return
        }
        save()
    }

    edit(changes) {
        const { title, description } = this.todo
        change(this, 'PUT', this.path, { title, description, ...changes })
    }

    // On Enter, and when the field is left.
    add({ target }) {
        const title = target.value.trim()
        if (title) {
            change(this, 'POST', 'todos', { parentId: this.todo.id, title })
        }
        target.value = ''
    }

    // An empty field leaves Escape to the page.
    clearOnEscape(event) {
        if (event.key === 'Escape' && event.target.value) {
            event.preventDefault()
            event.target.value = ''
        }
    }

    // Held by the handle it is sorted, or dropped onto a space of the menu.
    carry(event) {
        carry(event, this, this.todo.title, {
            onto: 'a[data-space]',
            take: (link) => {
                const spaceId = Number(link.dataset.space)
                // A subtask dropped onto its own space leaves its parent.
                if (spaceId !== this.todo.spaceId || this.todo.parentId) {
                    change(this, 'PUT', `${this.path}/place`, { spaceId })
                }
            },
        })
    }

    askToDelete() {
        emit(this, 'ask', {
            title: `Delete “${this.todo.title}” for good?`,
            action: 'Delete',
            danger: true,
            confirm: () => change(this, 'DELETE', this.path),
        })
    }

    render() {
        return html`
            <div class="row ${this.todo.done ? 'done' : ''}">
                <button class="grip" title="Drag to move" aria-label="Drag to move" @pointerdown=${this.carry}>
                    ${icons.grip}
                </button>
                <input type="checkbox" aria-label="Done" .checked=${live(!!this.todo.done)} @change=${this.tick} />
                ${this.renderTitle()} ${this.renderCount()}
                ${this.todo.parentId ? this.renderSubtaskTools() : this.renderStar()}
                <button class="quiet" aria-label="Details" aria-expanded=${this.open} @click=${this.toggle}>${this.open ? '▴' : '▾'}</button>
            </div>
            ${this.open ? this.renderDetails() : ''}
        `
    }

    renderTitle() {
        if (!this.open) {
            return html`<button class="title" @click=${this.toggle}>${this.todo.title}</button>`
        }

        return html`
            <editable-text
                class="title"
                placeholder="Title"
                required
                .value=${this.todo.title}
                @commit=${({ detail }) => this.edit({ title: detail })}
            ></editable-text>
        `
    }

    renderCount() {
        const done = this.subtasks.filter((child) => child.done).length

        return html`
            <span class="count">
                ${!this.open && this.todo.description ? html`<span title="Has a description">${icons.note}</span>` : ''}
                ${this.subtasks.length ? `${done}/${this.subtasks.length}` : ''}
            </span>
        `
    }

    renderStar() {
        return html`
            <button
                class="star"
                aria-label="Star"
                aria-pressed=${this.todo.starred}
                @click=${() => change(this, 'PUT', `${this.path}/star`, { starred: !this.todo.starred })}
            >
                ${this.todo.starred ? '★' : '☆'}
            </button>
        `
    }

    move(event) {
        change(this, 'PUT', `${this.path}/place`, { spaceId: Number(event.target.value) })
        event.target.value = ''
    }

    // A subtask is only deleted, it goes to the archive with its parent.
    renderSubtaskTools() {
        return this.open ? this.renderDeleteButton() : ''
    }

    renderDeleteButton() {
        return html`<button class="quiet danger tool" title="Delete" aria-label="Delete" @click=${this.askToDelete}>${icons.trash}</button>`
    }

    renderDetails() {
        return html`
            <div class="details">
                <editable-text
                    class="description ${this.todo.description ? '' : 'empty'}"
                    multiline
                    placeholder="Add a description"
                    .value=${this.todo.description}
                    @commit=${({ detail }) => this.edit({ description: detail })}
                ></editable-text>
                ${this.todo.parentId ? this.renderMove() : html`${this.renderSubtasks()} ${this.renderFooter()}`}
            </div>
        `
    }

    renderFooter() {
        return html`
            <footer>
                ${this.renderMove()}
                <button class="quiet tool" title="Archive" aria-label="Archive" @click=${() => change(this, 'POST', `${this.path}/archive`)}>
                    ${icons.archive}
                </button>
                ${this.renderDeleteButton()}
            </footer>
        `
    }

    renderSubtasks() {
        return html`
            <column-grid list>${repeat(
                this.reorder.arrange(this.subtasks),
                (child) => child.id,
                (child) =>
                    html`<todo-item child .todo=${child} .target=${this.target} .spaces=${this.spaces}></todo-item>`,
            )}</column-grid>
            <div class="add">
                <input
                    placeholder="+ Add a subtask"
                    autocomplete="off"
                    @change=${this.add}
                    @keydown=${this.clearOnEscape}
                />
            </div>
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
}

customElements.define('todo-item', TodoItem)
