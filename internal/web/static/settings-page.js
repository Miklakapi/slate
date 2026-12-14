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
            .row {
                flex-wrap: wrap;
            }

            form {
                display: flex;
                flex-wrap: wrap;
                gap: 6px;
                align-items: center;
            }

            input {
                flex: 1;
                min-width: 140px;
            }

            .row input {
                max-width: 320px;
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
        return html`
            <section>
                <h2>Spaces</h2>
                ${repeat(
                    this.spaces,
                    (space) => space.id,
                    (space) => html`
                        <div class="card row">
                            <input aria-label="Name" .value=${space.name} @change=${(event) => this.rename(space, event)} />
                            <color-picker .value=${space.color} @pick=${({ detail }) => this.edit(space, { color: detail })}></color-picker>
                            <button class="danger" @click=${() => this.askToDeleteSpace(space)}>Delete</button>
                        </div>
                    `,
                )}
            </section>
        `
    }

    renderPassword() {
        return html`
            <section>
                <h2>Your password</h2>
                <form class="card row" @submit=${this.changePassword}>
                    <input name="password" type="password" placeholder="Current password" autocomplete="current-password" required />
                    <input name="newPassword" type="password" placeholder="New password" autocomplete="new-password" minlength="8" required />
                    <input name="repeat" type="password" placeholder="Repeat the new password" autocomplete="new-password" required />
                    <button class="primary">Change</button>
                    <span class="context" role="status">${this.notice}</span>
                </form>
            </section>
        `
    }

    renderUsers() {
        return html`
            <section>
                <h2>Users</h2>
                ${repeat(
                    this.users,
                    (user) => user.id,
                    (user) => this.renderUser(user),
                )}
                <form class="card row" @submit=${this.addUser}>
                    <input name="username" placeholder="Username" autocomplete="off" required />
                    <input name="password" type="password" placeholder="Temporary password" autocomplete="new-password" minlength="8" required />
                    <button class="primary">Add user</button>
                </form>
            </section>
        `
    }

    renderUser(user) {
        const path = `users/${user.id}`

        return html`
            <div class="card row">
                <span class="title ${user.archived ? 'done' : ''}">${user.username}</span>
                ${user.id === this.me.id
                    ? html`<span class="context">you</span>`
                    : user.archived
                      ? html`<button @click=${() => this.askForPassword(user, 'Restore', 'POST', `${path}/restore`)}>Restore</button>`
                      : html`
                            <button @click=${() => this.askForPassword(user, 'Reset', 'PUT', `${path}/password`)}>Reset password</button>
                            <button class="danger" @click=${() => this.askToArchive(user)}>Archive</button>
                        `}
            </div>
        `
    }
}

customElements.define('settings-page', SettingsPage)
