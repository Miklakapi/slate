import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change } from './html.js'
import { controls, glass, wide } from './styles.js'
import './todo-link.js'

class DashboardPage extends LitElement {
    static properties = {
        spaces: { attribute: false },
        dashboard: { attribute: false },
        chosen: { state: true }, // The ID of the space to add to.
    }

    static styles = [
        controls,
        glass,
        wide,
        css`
            /* With the list of spaces it needs a line of its own on a phone. */
            form {
                min-width: 320px;
            }

            select {
                width: min(180px, 36%);
                min-width: 0;
                text-overflow: ellipsis;
            }

            .columns {
                display: grid;
                grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
                align-items: start;
                gap: 8px 12px;
                margin-top: 8px;
            }

            section {
                display: flex;
                flex-direction: column;
                gap: 6px;
                min-width: 0;
            }

            h2 {
                margin: 4px 4px 0;
                color: var(--muted);
                font-size: 13px;
            }

            section p {
                margin: 4px;
                font-size: 13px;
                text-align: left;
            }
        `,
    ]

    constructor() {
        super()
        // The same space is often used again.
        this.chosen = Number(localStorage.getItem('space'))
    }

    // The chosen space, or the first one if it is gone.
    get space() {
        return this.spaces.find((space) => space.id === this.chosen) ?? this.spaces[0]
    }

    choose(event) {
        this.chosen = Number(event.target.value)
        localStorage.setItem('space', this.chosen)
    }

    add(event) {
        event.preventDefault()
        const title = new FormData(event.target).get('title')
        change(this, 'POST', 'todos', { spaceId: this.space.id, title })
        event.target.reset()
    }

    render() {
        const { starred, added, changed } = this.dashboard

        return html`
            <header class="glass">
                <h1>Dashboard</h1>
                ${this.spaces.length ? this.renderForm() : ''}
            </header>
            ${starred.length || added.length || changed.length
                ? html`
                      <div class="columns">
                          ${this.renderColumn('Starred', starred)} ${this.renderColumn('Recently added', added)}
                          ${this.renderColumn('Recently changed', changed)}
                      </div>
                  `
                : html`<p>Wipe it clean.</p>`}
        `
    }

    renderForm() {
        return html`
            <form @submit=${this.add}>
                <input name="title" placeholder="Add a to-do" required autocomplete="off" />
                <select aria-label="Space" @change=${this.choose}>
                    ${this.spaces.map((space) => html`<option value=${space.id} ?selected=${space === this.space}>${space.name}</option>`)}
                </select>
                <button class="primary">Add</button>
            </form>
        `
    }

    renderColumn(title, todos) {
        return html`
            <section>
                <h2>${title}</h2>
                ${repeat(
                    todos,
                    (todo) => todo.id,
                    (todo) => html`<todo-link .todo=${todo} .space=${this.spaces.find((space) => space.id === todo.spaceId)}></todo-link>`,
                )}
                ${todos.length ? '' : html`<p>Nothing here.</p>`}
            </section>
        `
    }
}

customElements.define('dashboard-page', DashboardPage)
