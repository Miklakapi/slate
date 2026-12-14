import { LitElement, html, css, repeat, live } from './lit-all.min.js'
import { carry, Reorder } from './drag.js'
import { change, emit } from './html.js'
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
        css`
            :host {
                display: block;
                border: 1px solid var(--line);
                border-radius: 10px;
                background: var(--card);
                transition: box-shadow 150ms;
            }

            :host([open]) {
                box-shadow: 0 6px 20px rgb(31 42 28 / 10%);
            }

            /* A subtask is a plain line of its parent. */
            :host([child]) {
                border: none;
                border-top: 1px solid var(--line);
                border-radius: 0;
                background: none;
                box-shadow: none;
            }

            /* Where it will land. */
            :host([carried]) {
                border: 1px dashed var(--accent);
                opacity: 0.45;
            }

            .row {
                display: flex;
                align-items: center;
                gap: 9px;
                min-height: 38px;
                padding: 0 4px 0 3px;
            }

            :host([child]) .row {
                min-height: 30px;
                padding: 0;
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

            input[type='checkbox'] {
                flex: none;
                appearance: none;
                display: grid;
                place-content: center;
                width: 17px;
                height: 17px;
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
                text-align: left;
                overflow-wrap: anywhere;
            }

            /* The title stays where it was when it becomes editable. */
            editable-text.title {
                margin-left: -7px;
            }

            button.title {
                padding: 3px 0;
                border: none;
                background: none;
            }

            button.title:hover {
                background: none;
            }

            .done .title {
                color: var(--muted);
                text-decoration: line-through;
            }

            .count {
                display: flex;
                align-items: center;
                gap: 6px;
                color: var(--muted);
                font-size: 12px;
                white-space: nowrap;
            }

            .row button:not(.title) {
                padding: 2px 6px;
                line-height: 1.4;
            }

            .star {
                border: none;
                background: none;
                color: var(--muted);
                font-size: 15px;
            }

            .star[aria-pressed='true'] {
                color: #e6a100;
            }

            .details {
                display: flex;
                flex-direction: column;
                gap: 2px;
                padding: 0 8px 8px 45px;
            }

            :host([child]) .details {
                padding: 0 0 4px 49px;
            }

            /* A bar and grey letters tell a description from the subtasks. */
            .details > editable-text {
                margin-left: -6px;
                padding-left: 4px;
                border-left: 2px solid var(--pale);
                color: var(--muted);
                font-size: 12.5px;
            }

            :host([child]) .details > editable-text {
                margin-left: -12px;
            }

            .details > editable-text.empty {
                border-color: transparent;
                opacity: 0.7;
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

            footer {
                display: flex;
                justify-content: flex-end;
                gap: 2px;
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

            .tool {
                display: grid;
                place-items: center;
                width: 28px;
                height: 26px;
                min-height: 0;
            }

            footer .tool {
                padding: 0;
            }
        `,
    ]

    constructor() {
        super()
        this.subtasks = []
        this.open = false
        this.child = false
        this.reorder = new Reorder(this)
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
            emit(this, 'ask', { title: `${left} subtasks are not done. Tick them all?`, action: 'Tick all', confirm: save })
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
                <button class="grip" title="Drag to move" aria-label="Drag to move" @pointerdown=${(event) => carry(event, this)}>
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
                    class=${this.todo.description ? '' : 'empty'}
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
                    @keydown=${(event) => event.key === 'Escape' && (event.target.value = '')}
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
