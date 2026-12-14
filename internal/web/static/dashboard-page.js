import { LitElement, html, css, repeat } from './lit-all.min.js'
import { change } from './html.js'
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
            ${recent.length ? this.renderSection('Recently changed', recent) : ''}
            ${starred.length || recent.length ? '' : html`<p class="empty">Wipe it clean.</p>`}
        `
    }

    renderSection(title, todos) {
        return html`
            <section>
                <h2>${title}</h2>
                ${repeat(
                    todos,
                    (todo) => todo.id,
                    (todo) => this.renderTodo(todo),
                )}
            </section>
        `
    }

    renderTodo(todo) {
        const space = this.spaces.find((space) => space.id === todo.spaceId)

        return html`
            <div class="card row" data-color=${space?.color}>
                <span class="dot"></span>
                <a class="title ${todo.done ? 'done' : ''}" href="#${todo.spaceId}/${todo.id}">${todo.title}</a>
                <span class="context">${space?.name}${todo.parentTitle ? ` · ${todo.parentTitle}` : ''}</span>
                ${todo.parentId ? '' : this.renderStar(todo)}
            </div>
        `
    }

    renderStar({ id, starred }) {
        return html`
            <button class="star" aria-label="Star" aria-pressed=${starred} @click=${() => change(this, 'PUT', `todos/${id}/star`, { starred: !starred })}>
                ${starred ? '★' : '☆'}
            </button>
        `
    }
}

customElements.define('dashboard-page', DashboardPage)
