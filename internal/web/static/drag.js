import { change, emit, moved } from './html.js'

const edge = 40 // How close to the top or the bottom of a list it starts to scroll.

// Carries an element held by its handle. Its siblings give way at once. It can also
// be dropped onto something that matches `onto`, which then takes it.
export function carry(event, item, label, { onto, take } = {}) {
    if (event.button) {
        return
    }
    event.preventDefault()

    const listening = new AbortController()
    const home = scrollerOf(item)
    const chip = Object.assign(document.createElement('div'), { className: 'carried', textContent: label })
    let point = event
    let passed = null // The sibling it has just changed places with.
    let target = null
    let frame = 0

    const mark = (element) => {
        target?.classList.remove('over')
        target = element
        target?.classList.add('over')
    }

    const follow = (next) => {
        point = next
        chip.style.translate = `${point.clientX + 12}px ${point.clientY + 8}px`
        mark(onto && under(point)?.closest(onto))

        const other = [...item.parentElement.children].find((sibling) => sibling !== item && holds(sibling, point))
        // One that still glides is not where it seems to be.
        if (other === passed || other?.getAnimations().length) {
            return
        }
        passed = other
        if (other) {
            emit(item, 'carry-over', { from: item.key, to: other.key })
        }
    }

    // What the pointer is over scrolls, or else where the carried one comes from.
    const scroll = () => {
        const scroller = scrollerOf(under(point)) ?? home
        const box = scroller?.getBoundingClientRect()
        const way = !box ? 0 : point.clientY < box.top + edge ? -1 : point.clientY > box.bottom - edge ? 1 : 0
        const from = scroller?.scrollTop

        scroller?.scrollBy(0, way * 8)
        // What is under the pointer has changed.
        if (way && scroller.scrollTop !== from) {
            follow(point)
        }
        frame = requestAnimationFrame(scroll)
    }

    const end = (kept) => {
        const taker = target

        listening.abort()
        cancelAnimationFrame(frame)
        chip.remove()
        mark(null)
        item.removeAttribute('carried')
        swallowClick()
        emit(item, 'carry-end', { from: item.key, kept: kept && !taker })

        if (kept && taker) {
            take(taker)
        }
    }

    const { signal } = listening
    window.addEventListener('pointermove', follow, { signal })
    window.addEventListener('pointerup', () => end(true), { signal })
    window.addEventListener('pointercancel', () => end(false), { signal })
    // Before the page, which has its own use for Escape.
    const giveUp = (pressed) => {
        if (pressed.key === 'Escape') {
            pressed.preventDefault()
            end(false)
        }
    }
    window.addEventListener('keydown', giveUp, { signal, capture: true })

    document.body.append(chip)
    item.setAttribute('carried', '')
    follow(event)
    scroll()
}

// Letting go over a link is not a wish to follow it.
function swallowClick() {
    const swallow = (click) => click.preventDefault()
    window.addEventListener('click', swallow, { capture: true })
    setTimeout(() => window.removeEventListener('click', swallow, { capture: true }))
}

// The order of some things while one of them is carried among them, saved when it is put down.
export class Reorder {
    constructor(host, path) {
        this.host = host
        this.path = path // Where the new order is saved.
        this.items = []
        this.ids = null // Null while they are in the order of the server.
        this.carrying = false
        host.addEventListener('carry-over', (event) => this.move(event))
        host.addEventListener('carry-end', (event) => this.end(event))
    }

    arrange(items) {
        this.items = items
        return this.ids ? [...items].sort((a, b) => this.ids.indexOf(a.id) - this.ids.indexOf(b.id)) : items
    }

    // For when the server sends them again.
    forget() {
        if (!this.carrying) {
            this.ids = null
        }
    }

    move(event) {
        const { from, to } = event.detail
        const ids = this.ids ?? this.items.map((item) => item.id)

        if (ids.includes(from) && ids.includes(to)) {
            event.stopPropagation()
            this.carrying = true
            this.ids = moved(ids, from, to)
            this.host.requestUpdate()
        }
    }

    end(event) {
        if (!this.items.some((item) => item.id === event.detail.from)) {
            return
        }
        event.stopPropagation()
        this.carrying = false

        if (this.ids && event.detail.kept) {
            change(this.host, 'PUT', this.path, { ids: this.ids })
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
