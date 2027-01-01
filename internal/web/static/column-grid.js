import { LitElement, html, css } from './lit-all.min.js'

const gap = 6
const narrowest = 320
const most = 3
const glide = 150

export function columnsIn(width, space = gap) {
    const fitting = Math.floor((width + space) / (narrowest + space))
    return Math.max(1, Math.min(most, fitting))
}

// Lays its children out in columns, read from left to right, or as one list. A child stays
// in its column when another one grows, so opening one does not move its neighbours.
// Children that change their order glide to their new places.
class ColumnGrid extends LitElement {
    static properties = {
        list: { type: Boolean },
    }

    static styles = css`
        :host {
            display: grid;
            grid-auto-rows: 1px;
            column-gap: ${gap}px;
        }

        ::slotted(*) {
            align-self: start;
        }
    `

    constructor() {
        super()
        this.sizes = new ResizeObserver(() => this.later())
    }

    connectedCallback() {
        super.connectedCallback()
        this.sizes.observe(this)
        // Moving the grid in the page disconnects it, and the slot stays as it was.
        if (this.hasUpdated) {
            this.watch()
        }
    }

    disconnectedCallback() {
        this.sizes.disconnect()
        super.disconnectedCallback()
    }

    get items() {
        return this.shadowRoot.querySelector('slot').assignedElements()
    }

    watch() {
        this.items.forEach((child) => this.sizes.observe(child))
        this.later()
    }

    // Moving children while sizes are reported would loop, so it waits for the next frame.
    later() {
        cancelAnimationFrame(this.frame)
        this.frame = requestAnimationFrame(() => this.arrange())
    }

    arrange() {
        const space = this.list ? 0 : gap
        const count = this.list ? 1 : columnsIn(this.clientWidth)
        const ends = Array(count).fill(1)
        const items = this.items
        this.style.gridTemplateColumns = `repeat(${count}, minmax(0, 1fr))`

        items.forEach((child, index) => {
            const column = index % count
            const height = child.offsetHeight + space
            child.style.gridColumn = column + 1
            child.style.gridRow = `${ends[column]} / span ${height}`
            ends[column] += height
        })

        this.follow(items)
    }

    follow(items) {
        const before = this.places ?? new Map()
        const reordered = [...before.keys()].some((child, index) => child !== items[index])
        this.places = new Map(items.map((child) => [child, [child.offsetLeft, child.offsetTop]]))

        if (!reordered) {
            return
        }
        this.places.forEach(([left, top], child) => {
            const [fromLeft, fromTop] = before.get(child) ?? [left, top]
            if (fromLeft !== left || fromTop !== top) {
                child.animate({ translate: [`${fromLeft - left}px ${fromTop - top}px`, '0 0'] }, { duration: glide, easing: 'ease-out' })
            }
        })
    }

    render() {
        return html`<slot @slotchange=${this.watch}></slot>`
    }
}

customElements.define('column-grid', ColumnGrid)
