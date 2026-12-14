import { css } from './lit-all.min.js'

// The look of a to-do, the same in a space and in the archive.
export const card = css`
    :host {
        display: block;
        border: 1px solid var(--line);
        border-radius: 10px;
        background: var(--card);
        transition: box-shadow 150ms;
    }

    :host([open]) {
        box-shadow: 0 6px 20px rgb(31 42 28 / 10%);
    }

    /* A subtask is a plain line of its parent. */
    :host([child]) {
        border: none;
        border-top: 1px solid var(--line);
        border-radius: 0;
        background: none;
        box-shadow: none;
    }

    .row {
        display: flex;
        align-items: center;
        gap: 9px;
        min-height: 38px;
        padding: 0 4px 0 3px;
    }

    :host([child]) .row {
        min-height: 30px;
        padding: 0;
    }

    input[type='checkbox'] {
        flex: none;
        appearance: none;
        display: grid;
        place-content: center;
        width: 17px;
        height: 17px;
        min-height: 0;
        padding: 0;
        border: 2px solid var(--pale);
        border-radius: 50%;
        cursor: pointer;
    }

    input[type='checkbox']:checked {
        border-color: var(--accent);
        background: var(--accent);
    }

    input[type='checkbox']:checked::after {
        content: '✓';
        color: #fff;
        font-size: 11px;
    }

    .title {
        flex: 1;
        min-width: 0;
        text-align: left;
        overflow-wrap: anywhere;
    }

    button.title {
        padding: 3px 0;
        border: none;
        background: none;
    }

    button.title:hover {
        background: none;
    }

    .done .title {
        color: var(--muted);
        text-decoration: line-through;
    }

    /* A long name must not squeeze the title. */
    .where {
        max-width: 28%;
        overflow: hidden;
        color: var(--muted);
        font-size: 12px;
        white-space: nowrap;
        text-overflow: ellipsis;
    }

    .row .star {
        border: none;
        background: none;
        color: var(--muted);
        font-size: 15px;
    }

    .row .star[aria-pressed='true'] {
        color: #e6a100;
    }

    .count {
        display: flex;
        align-items: center;
        gap: 6px;
        color: var(--muted);
        font-size: 12px;
        white-space: nowrap;
    }

    .row button:not(.title) {
        padding: 2px 6px;
        line-height: 1.4;
    }

    .details {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding: 0 8px 8px 45px;
    }

    :host([child]) .details {
        padding: 0 0 4px 49px;
    }

    /* A bar and grey letters tell a description from the subtasks. */
    .details > .description {
        margin-left: -6px;
        padding-left: 4px;
        border-left: 2px solid var(--pale);
        color: var(--muted);
        font-size: 12.5px;
    }

    :host([child]) .details > .description {
        margin-left: -12px;
    }

    .details > .description.empty {
        border-color: transparent;
        opacity: 0.7;
    }

    footer {
        display: flex;
        justify-content: flex-end;
        gap: 2px;
    }

    .tool {
        display: grid;
        place-items: center;
        width: 28px;
        height: 26px;
        min-height: 0;
    }

    footer .tool {
        padding: 0;
    }
`
