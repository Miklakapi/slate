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
