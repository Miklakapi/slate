import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change, day } from './html.js'
import { colors, controls, glass, page } from './styles.js'

class DashboardPage extends LitElement {
    static properties = {
        spaces: { attribute: false },
        dashboard: { attribute: false },
    }

    static styles = [controls, glass, colors, page]

    render() {
        const starred = this.dashboard.starred.filter((todo) => !todo.done)
        const { recent } = this.dashboard

        return html`
            <header class="glass"><h1>Dashboard</h1></header>
            ${starred.length ? this.renderSection('Starred', starred) : ''}
            ${recent.length ? this.renderSection('Recently changed', recent, true) : ''}
            ${starred.length || recent.length ? '' : html`<p class="empty">Wipe it clean.</p>`}
        `
    }

    renderSection(title, todos, dated) {
        return html`
            <section>
                <h2>${title}</h2>
                ${repeat(
                    todos,
                    (todo) => todo.id,
                    (todo) => this.renderTodo(todo, dated),
                )}
            </section>
        `
    }

    renderTodo(todo, dated) {
        const space = this.spaces.find((space) => space.id === todo.spaceId)

        return html`
            <div class="card row" data-color=${space?.color}>
                <span class="dot"></span>
                <a class="title ${todo.done ? 'done' : ''}" href="#${todo.spaceId}/${todo.id}">${todo.title}</a>
                <span class="context">${space?.name}${todo.parentTitle ? ` · ${todo.parentTitle}` : ''}</span>
                ${dated ? html`<span class="context">${day(todo.updated)}</span>` : ''}
                <button
                    class="star"
                    aria-label="Star"
                    aria-pressed=${todo.starred}
                    @click=${() => change(this, 'PUT', `todos/${todo.id}/star`, { starred: !todo.starred })}
                >
                    ${todo.starred ? '★' : '☆'}
                </button>
            </div>
        `
    }
}

customElements.define('dashboard-page', DashboardPage)
