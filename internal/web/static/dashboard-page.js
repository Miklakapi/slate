import { LitElement, html, css, repeat } from './lit-all.min.js'
import { glass, wide } from './styles.js'
import './todo-link.js'

class DashboardPage extends LitElement {
    static properties = {
        spaces: { attribute: false },
        dashboard: { attribute: false },
    }

    static styles = [
        glass,
        wide,
        css`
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

    render() {
        const { starred, added, changed } = this.dashboard

        return html`
            <header class="glass"><h1>Dashboard</h1></header>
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
