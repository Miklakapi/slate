import { change, emit, moved } from './html.js'

const edge = 60 // How close to the top or the bottom the page starts to scroll.

// Carries a to-do held by its handle. Its siblings give way at once, and a space in the menu takes it.
export function carry(event, item) {
    if (event.button) {
        return
    }
    event.preventDefault()

    const listening = new AbortController()
    const scroller = scrollerOf(item)
    const chip = Object.assign(document.createElement('div'), { className: 'carried', textContent: item.todo.title })
    let point = event
    let passed = null // The sibling it has just changed places with.
    let space = null
    let frame = 0

    const mark = (link) => {
        space?.classList.remove('over')
        space = link
        space?.classList.add('over')
    }

    const follow = (next) => {
        point = next
        chip.style.translate = `${point.clientX + 12}px ${point.clientY + 8}px`
        mark(under(point)?.closest('a[data-space]'))

        const other = [...item.parentElement.children].find((sibling) => sibling !== item && holds(sibling, point))
        // One that still glides is not where it seems to be.
        if (other === passed || other?.getAnimations().length) {
            return
        }
        passed = other
        if (other) {
            emit(item, 'carry-over', { from: item.todo.id, to: other.todo.id })
        }
    }

    const scroll = () => {
        const way = point.clientY < edge ? -1 : point.clientY > window.innerHeight - edge ? 1 : 0
        scroller?.scrollBy(0, way * 10)
        frame = requestAnimationFrame(scroll)
    }

    const end = (kept) => {
        const spaceId = Number(space?.dataset.space)
        const elsewhere = spaceId && (spaceId !== item.todo.spaceId || item.todo.parentId)

        listening.abort()
        cancelAnimationFrame(frame)
        chip.remove()
        mark(null)
        item.removeAttribute('carried')
        emit(item, 'carry-end', { from: item.todo.id, kept: kept && !spaceId })

        if (kept && elsewhere) {
            change(item, 'PUT', `todos/${item.todo.id}/place`, { spaceId })
        }
    }

    const { signal } = listening
    window.addEventListener('pointermove', follow, { signal })
    window.addEventListener('pointerup', () => end(true), { signal })
    window.addEventListener('pointercancel', () => end(false), { signal })
    window.addEventListener('keydown', (pressed) => pressed.key === 'Escape' && end(false), { signal })

    document.body.append(chip)
    item.setAttribute('carried', '')
    follow(event)
    scroll()
}

// The order of some to-dos while one of them is carried among them, saved when it is put down.
export class Reorder {
    constructor(host) {
        this.host = host
        this.todos = []
        this.ids = null // Null while they are in the order of the server.
        this.carrying = false
        host.addEventListener('carry-over', (event) => this.move(event))
        host.addEventListener('carry-end', (event) => this.end(event))
    }

    arrange(todos) {
        this.todos = todos
        return this.ids ? [...todos].sort((a, b) => this.ids.indexOf(a.id) - this.ids.indexOf(b.id)) : todos
    }

    // For when the server sends the to-dos again.
    forget() {
        if (!this.carrying) {
            this.ids = null
        }
    }

    move(event) {
        const { from, to } = event.detail
        const ids = this.ids ?? this.todos.map((todo) => todo.id)

        if (ids.includes(from) && ids.includes(to)) {
            event.stopPropagation()
            this.carrying = true
            this.ids = moved(ids, from, to)
            this.host.requestUpdate()
        }
    }

    end(event) {
        if (!this.todos.some((todo) => todo.id === event.detail.from)) {
            return
        }
        event.stopPropagation()
        this.carrying = false

        if (this.ids && event.detail.kept) {
            change(this.host, 'PUT', 'todos/order', { ids: this.ids })
        } else {
            this.ids = null
            this.host.requestUpdate()
        }
    }
}

const holds = (element, { clientX, clientY }) => {
    const box = element.getBoundingClientRect()
    return clientX >= box.left && clientX <= box.right && clientY >= box.top && clientY <= box.bottom
}

// The element under the pointer, also inside shadow roots.
function under({ clientX, clientY }) {
    let element = document.elementFromPoint(clientX, clientY)
    let inner

    while ((inner = element?.shadowRoot?.elementFromPoint(clientX, clientY)) && inner !== element) {
        element = inner
    }
    return element
}

function scrollerOf(element) {
    while (element && !(element instanceof Element && getComputedStyle(element).overflowY === 'auto')) {
        element = element.assignedSlot ?? element.parentNode ?? element.host
    }
    return element
}
