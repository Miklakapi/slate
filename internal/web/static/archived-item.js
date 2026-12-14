import { LitElement, html, css, repeat } from './lit-all.min.js'
import { card } from './card.js'
import { change, emit } from './html.js'
import * as icons from './icons.js'
import { colors, controls } from './styles.js'
import './column-grid.js'

// A to-do of the archive: it looks like the others, but can only be restored or deleted.
class ArchivedItem extends LitElement {
    static properties = {
        todo: { attribute: false },
        subtasks: { attribute: false },
        space: { attribute: false },
        open: { type: Boolean, reflect: true },
        child: { type: Boolean, reflect: true },
    }

    static styles = [
        controls,
        colors,
        card,
        css`
            .row {
                padding-left: 11px;
            }

            :host([child]) .row {
                padding-left: 0;
            }

            input[type='checkbox'] {
                cursor: default;
            }

            /* A long name must not squeeze the title. */
            .where {
                max-width: 28%;
                overflow: hidden;
                color: var(--muted);
                font-size: 12px;
                white-space: nowrap;
                text-overflow: ellipsis;
            }

            .details {
                padding-left: 38px;
            }

            :host([child]) .details {
                padding-left: 26px;
            }

            .details > .description {
                margin: 0 0 0 1px;
                padding: 3px 7px 3px 11px;
                white-space: pre-wrap;
                overflow-wrap: anywhere;
            }
        `,
    ]

    constructor() {
        super()
        this.subtasks = []
        this.open = false
        this.child = false
    }

    toggle() {
        this.open = !this.open
    }

    askToDelete() {
        emit(this, 'ask', {
            title: `Delete “${this.todo.title}” for good?`,
            action: 'Delete',
            danger: true,
            confirm: () => change(this, 'DELETE', `todos/${this.todo.id}`),
        })
    }

    render() {
        const { title, done, parentTitle } = this.todo
        const where = parentTitle ?? this.space?.name

        return html`
            <div class="row ${done ? 'done' : ''}">
                ${this.child ? '' : html`<span class="dot" title=${this.space?.name} data-color=${this.space?.color}></span>`}
                <input type="checkbox" aria-label="Done" .checked=${done} disabled />
                <button class="title" @click=${this.toggle}>${title}</button>
                ${this.renderCount()} ${this.child ? '' : html`<span class="where" title=${where}>${where}</span>`}
                <button class="quiet" aria-label="Details" aria-expanded=${this.open} @click=${this.toggle}>${this.open ? '▴' : '▾'}</button>
            </div>
            ${this.open ? this.renderDetails() : ''}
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

    renderDetails() {
        return html`
            <div class="details">
                ${this.todo.description ? html`<p class="description">${this.todo.description}</p>` : ''}
                <column-grid list>${repeat(
                    this.subtasks,
                    (child) => child.id,
                    (child) => html`<archived-item child .todo=${child}></archived-item>`,
                )}</column-grid>
                ${this.child ? '' : this.renderFooter()}
            </div>
        `
    }

    renderFooter() {
        return html`
            <footer>
                <button class="quiet tool" title="Restore" aria-label="Restore" @click=${() => change(this, 'POST', `todos/${this.todo.id}/restore`)}>
                    ${icons.restore}
                </button>
                <button class="quiet danger tool" title="Delete" aria-label="Delete" @click=${this.askToDelete}>${icons.trash}</button>
            </footer>
        `
    }
}

customElements.define('archived-item', ArchivedItem)
