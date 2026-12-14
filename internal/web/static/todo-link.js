import { LitElement, html, css } from './lit-all.min.js'
import { card } from './card.js'
import { change } from './html.js'
import { colors, controls } from './styles.js'

// A to-do on the dashboard, it leads to where it lives.
class TodoLink extends LitElement {
    static properties = {
        todo: { attribute: false },
        space: { attribute: false },
    }

    static styles = [
        controls,
        colors,
        card,
        css`
            .row {
                padding-left: 11px;
            }

            a.title {
                display: flex;
                align-items: center;
                align-self: stretch;
                color: inherit;
                text-decoration: none;
            }

            /* A subtask has no star after it. */
            .where:last-child {
                margin-right: 9px;
            }

            :host(:hover) {
                background: #fff;
            }
        `,
    ]

    render() {
        const { id, spaceId, title, parentId, parentTitle, starred } = this.todo
        const where = parentTitle ?? this.space?.name

        return html`
            <div class="row">
                <span class="dot" data-color=${this.space?.color}></span>
                <a class="title" href="#${spaceId}/${id}">${title}</a>
                <span class="where" title=${where}>${where}</span>
                ${parentId ? '' : this.renderStar(id, starred)}
            </div>
        `
    }

    renderStar(id, starred) {
        return html`
            <button class="star" aria-label="Star" aria-pressed=${starred} @click=${() => change(this, 'PUT', `todos/${id}/star`, { starred: !starred })}>
                ${starred ? '★' : '☆'}
            </button>
        `
    }
}

customElements.define('todo-link', TodoLink)
