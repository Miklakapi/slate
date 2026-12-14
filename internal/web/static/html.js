export const emit = (element, name, detail) =>
    element.dispatchEvent(new CustomEvent(name, { detail, bubbles: true, composed: true }))

// Asks the board to change something on the server.
export const change = (element, method, path, body) => emit(element, 'save', { method, path, body })

// moved returns the IDs with one of them put where another one is.
export function moved(ids, from, to) {
    const next = ids.filter((id) => id !== from)
    next.splice(ids.indexOf(to), 0, from)
    return next
}

// Handlers that let an element be dragged onto its siblings of the same kind.
export const sortable = (element, kind, id) => ({
    start: (event) => {
        event.stopPropagation()
        event.dataTransfer.setData(kind, id)
    },
    over: (event) => {
        if (event.dataTransfer.types.includes(kind)) {
            event.preventDefault()
            event.stopPropagation()
        }
    },
    drop: (event) => {
        const from = Number(event.dataTransfer.getData(kind))
        if (from) {
            event.preventDefault()
            event.stopPropagation()
            emit(element, `sort-${kind}`, { from, to: id })
        }
    },
})

// Who did it is named only when there is somebody else it could have been.
export const byUser = (users, id) => (users.length > 1 ? ` by ${users.find((user) => user.id === id)?.username}` : '')

export const day = (time) => new Date(time).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
