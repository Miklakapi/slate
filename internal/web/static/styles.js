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
