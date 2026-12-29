import { html } from './lit-all.min.js'

const icon = (path) => html`
    <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.8"
        stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d=${path} />
    </svg>
`

export const grip = icon('M5 8h14M5 12h14M5 16h14')
export const note = icon('M6 3h8l4 4v14H6zM9 12h6M9 16h6')
export const archive = icon('M4 4h16v4H4zM6 8v12h12V8M10 12h4')
export const collapse = icon('M7 4l5 5 5-5M7 20l5-5 5 5')
export const restore = icon('M4 5v5h5M4.5 10a8 8 0 1 1 .5 6')
export const trash = icon('M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5')
