import { css } from './lit-all.min.js'

export const controls = css`
    button,
    select,
    input,
    textarea {
        box-sizing: border-box;
        padding: 4px 10px;
        border: 1px solid var(--line);
        border-radius: 8px;
        background: var(--card);
        color: inherit;
        font: inherit;
        transition:
            background-color 120ms,
            border-color 120ms,
            transform 80ms;
    }

    button,
    select {
        cursor: pointer;
    }

    /* The arrow of the browser sits right at the edge. */
    select {
        appearance: none;
        padding-right: 30px;
        background-image: url(arrow.svg);
        background-repeat: no-repeat;
        background-position: right 11px center;
    }

    button:not(:disabled):hover,
    select:hover {
        border-color: var(--pale);
        background-color: #fff;
    }

    button:not(:disabled):active {
        transform: translateY(1px);
    }

    button.primary {
        border-color: var(--accent);
        background: var(--accent);
        color: #fff;
    }

    /* It stays green, the white of the other buttons would hide its label. */
    button.primary:not(:disabled):hover {
        border-color: var(--accent);
        background-color: var(--accent);
        filter: brightness(1.12);
    }

    button.quiet {
        border-color: transparent;
        background: none;
        color: var(--muted);
    }

    button.danger {
        color: var(--danger);
    }

    textarea {
        resize: vertical;
    }

    /* Fingers need more room, and iOS zooms into inputs with a smaller font. */
    @media (pointer: coarse) {
        button,
        select,
        input,
        textarea {
            min-height: 36px;
            font-size: 16px;
        }
    }

    :focus-visible {
        outline: 2px solid var(--accent);
        outline-offset: 2px;
    }
`

// For components rendered in light DOM, which have no :host to keep their styles to.
export function styleTag(tag, ...styles) {
    const sheet = new CSSStyleSheet()
    sheet.replaceSync(`${tag} { ${styles.join('\n')} }`)
    document.adoptedStyleSheets.push(sheet)
}

export const glass = css`
    .glass {
        border: 1px solid rgb(255 255 255 / 70%);
        border-radius: 14px;
        background: var(--glass);
        box-shadow: 0 8px 32px rgb(31 42 28 / 8%);
        backdrop-filter: blur(24px) saturate(180%);
        -webkit-backdrop-filter: blur(24px) saturate(180%);
    }
`

// The colours of a space. Inline styles are blocked, so they are chosen by an attribute.
export const colorNames = ['green', 'blue', 'orange', 'purple', 'red', 'gray']

export const colors = css`
    [data-color] {
        --color: #b6d7a8;
    }
    [data-color='blue'] {
        --color: #9fc5f8;
    }
    [data-color='orange'] {
        --color: #f6b26b;
    }
    [data-color='purple'] {
        --color: #b4a7d6;
    }
    [data-color='red'] {
        --color: #ea9999;
    }
    [data-color='gray'] {
        --color: #b7b7b7;
    }

    .dot {
        flex: none;
        width: 10px;
        height: 10px;
        border-radius: 50%;
        background: var(--color);
    }
`

// A page of columns: it takes the whole width, and its header stays in sight.
export const wide = css`
    :host {
        display: block;
        max-width: 1500px;
        margin: 0 auto;
    }

    header {
        position: sticky;
        z-index: 1;
        top: 0;
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 10px 20px;
        padding: 8px 8px 8px 14px;
    }

    h1 {
        display: flex;
        align-items: center;
        gap: 8px;
        margin: 0;
        font-size: 17px;
        overflow-wrap: anywhere;
    }

    form {
        display: flex;
        flex: 1;
        gap: 8px;
        min-width: 240px;
    }

    input {
        flex: 1;
        min-width: 0;
    }

    column-grid {
        margin-top: 8px;
    }

    p {
        margin: 48px 0;
        color: var(--muted);
        text-align: center;
    }
`

// The narrow page of the settings: a header, sections and rows.
export const page = css`
    & {
        display: block;
        max-width: 820px;
        margin: 0 auto;
    }

    header {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 8px;
        padding: 10px 12px;
    }

    h1 {
        margin: 0;
        font-size: 17px;
    }

    section {
        display: flex;
        flex-direction: column;
        gap: 3px;
        margin-top: 8px;
    }

    h2 {
        margin: 4px 4px 2px;
        color: var(--muted);
        font-size: 13px;
    }

    .card {
        padding: 3px 4px 3px 10px;
        border: 1px solid var(--line);
        border-radius: 9px;
        background: var(--card);
    }

    .row {
        display: flex;
        align-items: center;
        gap: 8px;
        min-height: 26px;
    }

    .done {
        color: var(--muted);
        text-decoration: line-through;
    }

    .context {
        color: var(--muted);
        font-size: 12px;
    }

    .row button:not(.title) {
        padding: 2px 8px;
        font-size: 12px;
    }
`
