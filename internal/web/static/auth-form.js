import { LitElement, html, css } from './lit-all.min.js'
import { request } from './api.js'
import { emit } from './html.js'
import { controls, glass, styleTag } from './styles.js'

const modes = {
    setup: { title: 'Set the password of admin', button: 'Start', method: 'POST', path: 'api/account' },
    login: { title: 'Slate', button: 'Log in', method: 'POST', path: 'api/login' },
    change: { title: 'Choose your own password', button: 'Save', method: 'PUT', path: 'api/account/password' },
}

styleTag(
    'slate-app auth-form',
    controls,
    glass,
    css`
    form {
        display: flex;
        flex-direction: column;
        gap: 12px;
        width: min(340px, calc(100vw - 48px));
        box-sizing: border-box;
        margin: 14vh auto 0;
        padding: 28px;
    }

    img {
        align-self: center;
    }

    h1 {
        margin: 0 0 4px;
        font-size: 20px;
        text-align: center;
    }

    p {
        margin: 0;
        color: var(--danger);
    }
    `,
)

class AuthForm extends LitElement {
    static properties = {
        mode: {},
        error: { state: true },
        codeRequired: { state: true },
    }

    constructor() {
        super()
        this.error = ''
        this.codeRequired = false
    }

    // Password managers do not fill fields inside a shadow root.
    createRenderRoot() {
        return this
    }

    async submit(event) {
        event.preventDefault()
        const fields = Object.fromEntries(new FormData(event.target))

        if ('repeat' in fields && fields.repeat !== (fields.newPassword ?? fields.password)) {
            this.error = 'The passwords differ'
            return
        }

        const { method, path } = modes[this.mode]
        const options = { method, body: JSON.stringify(fields) }

        try {
            // A wrong login must not be sent again after a refresh, it would count twice.
            const response = await (this.mode === 'change' ? request(path, options) : fetch(path, options))
            if (!response.ok) {
                this.refused((await response.text()).trim())
                return
            }

            emit(this, 'entered')
        } catch (error) {
            this.error = `Cannot reach Slate: ${error.message}`
        }
    }

    // The second step is asked for only after a good password.
    refused(reason) {
        if (reason !== 'code required') {
            this.error = reason
            return
        }

        this.error = ''
        // After a reset the new password is saved, but the code still has to be given at the login.
        if (this.mode === 'setup') {
            emit(this, 'entered')
            return
        }
        this.codeRequired = true
    }

    updated(changed) {
        if (changed.has('codeRequired') && this.codeRequired) {
            this.querySelector('[name=code]').focus()
        }
    }

    render() {
        const { title, button } = modes[this.mode]

        return html`
            <form class="glass" @submit=${this.submit}>
                <img src="logo.svg" alt="" width="72" height="72" />
                <h1>${title}</h1>
                ${this.renderFields()} ${this.error ? html`<p role="alert">${this.error}</p>` : ''}
                <button class="primary">${button}</button>
            </form>
        `
    }

    renderFields() {
        if (this.mode === 'login') {
            return html`
                <input name="username" placeholder="Username" autocomplete="username" required />
                ${this.renderPassword('password', 'Password', 'current-password')}
                ${this.codeRequired ? this.renderCode() : ''}
            `
        }

        if (this.mode === 'setup') {
            return html`
                ${this.renderPassword('password', 'Password', 'new-password')}
                ${this.renderPassword('repeat', 'Repeat the password', 'new-password')}
            `
        }

        return html`
            ${this.renderPassword('password', 'Temporary password', 'current-password')}
            ${this.renderPassword('newPassword', 'New password', 'new-password')}
            ${this.renderPassword('repeat', 'Repeat the new password', 'new-password')}
        `
    }

    renderCode() {
        return html`<input name="code" inputmode="numeric" placeholder="Code from the authenticator app" autocomplete="one-time-code" required />`
    }

    renderPassword(name, label, autocomplete) {
        return html`<input name=${name} type="password" placeholder=${label} autocomplete=${autocomplete} required />`
    }
}

customElements.define('auth-form', AuthForm)
