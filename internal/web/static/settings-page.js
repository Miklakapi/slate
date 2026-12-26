import { LitElement, html, css, repeat } from './lit-all.min.js'
import { call } from './api.js'
import { copy } from './clipboard.js'
import { change, emit } from './html.js'
import { deviceName } from './device-name.js'
import { colors, controls, glass, page, styleTag } from './styles.js'
import './color-picker.js'

styleTag(
    'slate-app slate-board settings-page',
    controls,
    glass,
    colors,
    page,
    css`
    & {
        display: block;
        max-width: 640px;
        margin: 0 auto;
    }

    /* One card for a section, with lines between its rows. */
    .card {
        padding: 0 14px;
    }

    .card > *,
    .list > * {
        padding: 10px 0;
    }

    .card > * + *,
    .list > * + * {
        border-top: 1px solid var(--line);
    }

    /* A long list scrolls, so the sections below stay close. The scrollbar sits at the edge of the card. */
    .card > .list {
        max-height: 320px;
        margin: 0 -14px;
        padding: 0 14px;
        overflow-y: auto;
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

    .device {
        display: flex;
        flex-direction: column;
    }

    .row button:not(.title) {
        padding: 4px 10px;
    }

    .error {
        color: var(--danger);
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

    .stack label {
        display: flex;
        align-items: center;
        align-self: stretch;
        gap: 8px;
    }

    .stack label input {
        flex: 1;
        width: auto;
        min-width: 0;
    }

    .stack img {
        width: 200px;
        border-radius: 12px;
    }

    .stack div {
        display: flex;
        align-items: center;
        gap: 10px;
    }
    `,
)

class SettingsPage extends LitElement {
    static properties = {
        me: { attribute: false },
        spaces: { attribute: false },
        users: { attribute: false },
        notice: { state: true },
        tokens: { state: true },
        tokenError: { state: true },
        token: { state: true },
        copied: { state: true },
        devices: { state: true },
        deviceError: { state: true },
        secondStep: { state: true },
        newSecret: { state: true },
        secondStepError: { state: true },
    }

    constructor() {
        super()
        this.notice = ''
        this.tokens = []
        this.tokenError = ''
        this.token = ''
        this.copied = ''
        this.devices = []
        this.deviceError = ''
        this.secondStep = null
        this.newSecret = null
        this.secondStepError = ''
    }

    // Password managers do not fill fields inside a shadow root.
    createRenderRoot() {
        return this
    }

    connectedCallback() {
        super.connectedCallback()
        this.loadTokens()
        this.loadDevices()
        this.loadSecondStep()
    }

    async loadTokens() {
        this.tokens = await call('GET', 'mcp-tokens')
    }

    async createToken(event) {
        event.preventDefault()
        const form = event.target
        await this.changeTokens(async () => {
            this.token = (await call('POST', 'mcp-tokens', Object.fromEntries(new FormData(form)))).token
            form.reset()
        })
    }

    async removeToken(id) {
        await this.changeTokens(async () => {
            await call('DELETE', `mcp-tokens/${id}`)
            // It may be the one still on the screen.
            this.token = ''
        })
    }

    async changeTokens(change) {
        try {
            await change()
            this.tokenError = ''
        } catch (error) {
            this.tokenError = error.message
        }
        await this.loadTokens()
    }

    async copy(value) {
        this.copied = (await copy(value)) ? value : ''
    }

    askToRemoveToken({ id, name }) {
        emit(this, 'ask', {
            title: `Remove the token “${name}”? The assistant using it stops working.`,
            action: 'Remove',
            confirm: () => this.removeToken(id),
        })
    }

    async loadDevices() {
        this.devices = await call('GET', 'sessions')
    }

    async logOutDevices(path) {
        try {
            await call('DELETE', path)
            this.deviceError = ''
        } catch (error) {
            this.deviceError = error.message
        }
        await this.loadDevices()
    }

    askToLogOut({ id, userAgent }) {
        emit(this, 'ask', {
            title: `Log out ${deviceName(userAgent)}?`,
            action: 'Log out',
            confirm: () => this.logOutDevices(`sessions/${id}`),
        })
    }

    askToLogOutOthers() {
        emit(this, 'ask', {
            title: 'Log out every device except this one?',
            action: 'Log out',
            confirm: () => this.logOutDevices('sessions'),
        })
    }

    async loadSecondStep() {
        this.secondStep = await call('GET', 'totp')
    }

    async askForSecret(event) {
        event.preventDefault()
        const { password } = Object.fromEntries(new FormData(event.target))
        await this.changeSecondStep(async () => {
            this.newSecret = await call('POST', 'totp', { username: this.me.username, password })
        })
    }

    async turnOnSecondStep(event) {
        event.preventDefault()
        const fields = Object.fromEntries(new FormData(event.target))
        await this.changeSecondStep(async () => {
            await call('POST', 'totp/enable', fields)
            this.newSecret = null
            // The other devices are logged out by it.
            await this.loadDevices()
        })
    }

    async turnOffSecondStep(password) {
        await this.changeSecondStep(() => call('DELETE', 'totp', { username: this.me.username, password }))
    }

    async changeSecondStep(change) {
        try {
            await change()
            this.secondStepError = ''
        } catch (error) {
            this.secondStepError = error.message
        }
        await this.loadSecondStep()
    }

    cancelSecondStep() {
        this.newSecret = null
        this.secondStepError = ''
    }

    askToTurnOffSecondStep() {
        emit(this, 'ask', {
            title: 'Turn off the two-step login? The password alone will be enough to log in.',
            action: 'Turn off',
            field: { type: 'password', label: 'Password', autocomplete: 'current-password' },
            confirm: (password) => this.turnOffSecondStep(password),
        })
    }

    edit({ id, name, color }, changes) {
        change(this, 'PUT', `spaces/${id}`, { name, color, ...changes })
    }

    rename(space, event) {
        const name = event.target.value.trim()
        // The old name is back until the server takes the new one.
        event.target.value = space.name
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
            // The other devices are logged out by it.
            await this.loadDevices()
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

    askToTurnOffSecondStepOf({ id, username }) {
        emit(this, 'ask', {
            title: `Turn off the two-step login of ${username}? Their password alone will be enough to log in.`,
            action: 'Turn off',
            confirm: () => change(this, 'DELETE', `users/${id}/totp`),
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
            ${this.renderSpaces()} ${this.renderAssistant()} ${this.renderPassword()} ${this.renderSecondStep()}
            ${this.renderDevices()} ${this.me.admin ? this.renderUsers() : ''}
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
                    <div class="list">
                        ${repeat(
                            this.spaces,
                            (space) => space.id,
                            (space) => this.renderSpace(space),
                        )}
                    </div>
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

    renderAssistant() {
        return html`
            <section>
                <h2>AI assistant</h2>
                <div class="card">
                    ${this.tokens.length
                        ? html`<div class="list">
                              ${repeat(
                                  this.tokens,
                                  (token) => token.id,
                                  (token) => this.renderToken(token),
                              )}
                          </div>`
                        : ''}
                    <form class="row" @submit=${this.createToken}>
                        <input name="name" placeholder="Name of the token, e.g. laptop" autocomplete="off" required />
                        <button class="primary">Create token</button>
                    </form>
                    ${this.tokenError ? html`<div class="error" role="alert">${this.tokenError}</div>` : ''}
                    ${this.token ? this.renderConnection() : ''}
                </div>
            </section>
        `
    }

    renderToken(token) {
        return html`
            <div class="row">
                <span>${token.name}</span>
                <button class="danger end" @click=${() => this.askToRemoveToken(token)}>Remove</button>
            </div>
        `
    }

    renderConnection() {
        return html`
            <div class="stack">
                <span class="context">
                    Add an HTTP MCP server to your assistant: the address of Slate ending in /mcp, with the header “Authorization: Bearer
                    &lt;token&gt;”. The token is shown only now.
                </span>
                ${this.renderCopyable('Token', this.token)}
            </div>
        `
    }

    renderCopyable(label, value) {
        return html`
            <label>
                <input readonly aria-label=${label} .value=${value} />
                <button type="button" @click=${() => this.copy(value)}>${this.copied === value ? 'Copied' : 'Copy'}</button>
            </label>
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

    renderSecondStep() {
        if (!this.secondStep) {
            return ''
        }

        return html`
            <section>
                <h2>Two-step login</h2>
                <div class="card">
                    ${this.secondStep.enabled ? this.renderEnabled() : this.newSecret ? this.renderNewSecret() : this.renderDisabled()}
                    ${this.secondStepError ? html`<div class="error" role="alert">${this.secondStepError}</div>` : ''}
                </div>
            </section>
        `
    }

    renderDisabled() {
        return html`
            <form class="stack" @submit=${this.askForSecret}>
                <span class="context">Ask also for a code from an authenticator app at every login.</span>
                <input name="password" type="password" placeholder="Password" autocomplete="current-password" required />
                <button class="primary">Turn on</button>
            </form>
        `
    }

    renderNewSecret() {
        return html`
            <form class="stack" @submit=${this.turnOnSecondStep}>
                <span class="context">
                    Scan the QR code with your authenticator app or type the secret into it, then enter the code it shows. There are no
                    recovery codes. Your other devices will be logged out.
                </span>
                <img src=${this.newSecret.qr} alt="QR code of the secret" />
                ${this.renderCopyable('Secret', this.newSecret.secret)}
                <input name="code" inputmode="numeric" placeholder="Code from the app" autocomplete="one-time-code" required />
                <div>
                    <button class="primary">Confirm</button>
                    <button type="button" @click=${this.cancelSecondStep}>Cancel</button>
                </div>
            </form>
        `
    }

    renderEnabled() {
        return html`
            <div class="row">
                <span>A code is asked for at every login.</span>
                <button class="danger end" @click=${this.askToTurnOffSecondStep}>Turn off</button>
            </div>
        `
    }

    renderDevices() {
        return html`
            <section>
                <h2>Logged in devices</h2>
                <div class="card">
                    <div class="list">
                        ${repeat(
                            this.devices,
                            (device) => device.id,
                            (device) => this.renderDevice(device),
                        )}
                    </div>
                    ${this.devices.length > 1
                        ? html`<div class="row">
                              <button class="danger end" @click=${this.askToLogOutOthers}>Log out all others</button>
                          </div>`
                        : ''}
                    ${this.deviceError ? html`<div class="error" role="alert">${this.deviceError}</div>` : ''}
                </div>
            </section>
        `
    }

    renderDevice(device) {
        const { userAgent, address, refreshed, current } = device

        return html`
            <div class="row">
                <div class="device">
                    <span>${deviceName(userAgent)}</span>
                    <span class="context">${address}, active ${new Date(refreshed).toLocaleString()}</span>
                </div>
                ${current
                    ? html`<span class="badge end">this device</span>`
                    : html`<button class="danger end" @click=${() => this.askToLogOut(device)}>Log out</button>`}
            </div>
        `
    }

    renderUsers() {
        return html`
            <section>
                <h2>Users</h2>
                <div class="card">
                    <div class="list">
                        ${repeat(
                            this.users,
                            (user) => user.id,
                            (user) => this.renderUser(user),
                        )}
                    </div>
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
                            ${user.totp ? html`<button class="end" @click=${() => this.askToTurnOffSecondStepOf(user)}>Turn off two-step</button>` : ''}
                            <button class=${user.totp ? '' : 'end'} @click=${() => this.askForPassword(user, 'Reset', 'PUT', `${path}/password`)}>
                                Reset password
                            </button>
                            <button class="danger" @click=${() => this.askToArchive(user)}>Archive</button>
                        `}
            </div>
        `
    }
}

customElements.define('settings-page', SettingsPage)
