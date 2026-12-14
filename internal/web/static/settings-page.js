import { LitElement, html, css, repeat } from './lit-all.min.js'
import { call } from './api.js'
import { change, emit } from './html.js'
import { colors, controls, glass, page } from './styles.js'
import './color-picker.js'

class SettingsPage extends LitElement {
    static properties = {
        me: { attribute: false },
        spaces: { attribute: false },
        users: { attribute: false },
        notice: { state: true },
    }

    static styles = [
        controls,
        glass,
        colors,
        page,
        css`
            :host {
                display: block;
                max-width: 640px;
                margin: 0 auto;
            }

            /* One card for a section, with lines between its rows. */
            .card {
                padding: 0 14px;
            }

            .card > * {
                padding: 10px 0;
            }

            .card > * + * {
                border-top: 1px solid var(--line);
            }

            .row {
                flex-wrap: wrap;
            }

            .row input {
                flex: 1;
                min-width: 140px;
            }

            .row .end {
                margin-left: auto;
            }

            .row button:not(.title) {
                padding: 4px 10px;
            }

            .badge {
                padding: 0 8px;
                border-radius: 99px;
                background: color-mix(in srgb, var(--pale) 45%, transparent);
                color: var(--accent);
                font-size: 12px;
            }

            .stack {
                display: flex;
                flex-direction: column;
                align-items: flex-start;
                gap: 8px;
            }

            .stack input {
                width: min(320px, 100%);
            }

            .stack div {
                display: flex;
                align-items: center;
                gap: 10px;
            }
        `,
    ]

    constructor() {
        super()
        this.notice = ''
    }

    edit({ id, name, color }, changes) {
        change(this, 'PUT', `spaces/${id}`, { name, color, ...changes })
    }

    rename(space, event) {
        const name = event.target.value.trim()
        if (name) {
            this.edit(space, { name })
        }
    }

    askToDeleteSpace({ id, name }) {
        emit(this, 'ask', {
            title: `This deletes the space “${name}” with all its to-dos, also the archived ones, for good. Type its name to confirm.`,
            action: 'Delete everything',
            danger: true,
            field: { type: 'text', label: 'Name of the space' },
            mustType: name,
            confirm: () => change(this, 'DELETE', `spaces/${id}`, { name }),
        })
    }

    async changePassword(event) {
        event.preventDefault()
        const form = event.target
        const { password, newPassword, repeat } = Object.fromEntries(new FormData(form))

        if (newPassword !== repeat) {
            this.notice = 'The passwords differ'
            return
        }

        try {
            await call('PUT', 'account/password', { password, newPassword })
            this.notice = 'Password changed'
            form.reset()
        } catch (error) {
            this.notice = error.message
        }
    }

    addUser(event) {
        event.preventDefault()
        change(this, 'POST', 'users', Object.fromEntries(new FormData(event.target)))
        event.target.reset()
    }

    askForPassword({ username }, action, method, path) {
        emit(this, 'ask', {
            title: `A temporary password for ${username}. It has to be changed at the next login.`,
            action,
            field: { type: 'password', label: 'Temporary password', minlength: 8 },
            confirm: (password) => change(this, method, path, { password }),
        })
    }

    askToArchive({ id, username }) {
        emit(this, 'ask', {
            title: `Archive ${username}? They cannot log in until restored.`,
            action: 'Archive',
            confirm: () => change(this, 'DELETE', `users/${id}`),
        })
    }

    render() {
        return html`
            <header class="glass"><h1>Settings</h1></header>
            ${this.renderSpaces()} ${this.renderPassword()} ${this.me.admin ? this.renderUsers() : ''}
        `
    }

    renderSpaces() {
        if (!this.spaces.length) {
            return ''
        }

        return html`
            <section>
                <h2>Spaces</h2>
                <div class="card">
                    ${repeat(
                        this.spaces,
                        (space) => space.id,
                        (space) => this.renderSpace(space),
                    )}
                </div>
            </section>
        `
    }

    renderSpace(space) {
        return html`
            <div class="row">
                <input aria-label="Name" .value=${space.name} @change=${(event) => this.rename(space, event)} />
                <color-picker .value=${space.color} @pick=${({ detail }) => this.edit(space, { color: detail })}></color-picker>
                <button class="danger end" @click=${() => this.askToDeleteSpace(space)}>Delete</button>
            </div>
        `
    }

    renderPassword() {
        return html`
            <section>
                <h2>Your password</h2>
                <div class="card">
                    <form class="stack" @submit=${this.changePassword}>
                        <input name="password" type="password" placeholder="Current password" autocomplete="current-password" required />
                        <input name="newPassword" type="password" placeholder="New password" autocomplete="new-password" minlength="8" required />
                        <input name="repeat" type="password" placeholder="Repeat the new password" autocomplete="new-password" required />
                        <div>
                            <button class="primary">Change password</button>
                            <span class="context" role="status">${this.notice}</span>
                        </div>
                    </form>
                </div>
            </section>
        `
    }

    renderUsers() {
        return html`
            <section>
                <h2>Users</h2>
                <div class="card">
                    ${repeat(
                        this.users,
                        (user) => user.id,
                        (user) => this.renderUser(user),
                    )}
                    <form class="row" @submit=${this.addUser}>
                        <input name="username" placeholder="Username" autocomplete="off" required />
                        <input name="password" type="password" placeholder="Temporary password" autocomplete="new-password" minlength="8" required />
                        <button class="primary">Add user</button>
                    </form>
                </div>
            </section>
        `
    }

    renderUser(user) {
        const path = `users/${user.id}`

        return html`
            <div class="row">
                <span class=${user.archived ? 'done' : ''}>${user.username}</span>
                ${user.id === this.me.id
                    ? html`<span class="badge">you</span>`
                    : user.archived
                      ? html`<button class="end" @click=${() => this.askForPassword(user, 'Restore', 'POST', `${path}/restore`)}>Restore</button>`
                      : html`
                            <button class="end" @click=${() => this.askForPassword(user, 'Reset', 'PUT', `${path}/password`)}>Reset password</button>
                            <button class="danger" @click=${() => this.askToArchive(user)}>Archive</button>
                        `}
            </div>
        `
    }
}

customElements.define('settings-page', SettingsPage)
