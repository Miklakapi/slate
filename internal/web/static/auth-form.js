import { LitElement, html, css } from './lit-all.min.js'
import { request } from './api.js'
import { emit } from './html.js'
import { controls, glass } from './styles.js'

const modes = {
    setup: { title: 'Set the password of admin', button: 'Start', method: 'POST', path: 'api/account' },
    login: { title: 'Slate', button: 'Log in', method: 'POST', path: 'api/login' },
    change: { title: 'Choose your own password', button: 'Save', method: 'PUT', path: 'api/account/password' },
}

class AuthForm extends LitElement {
    static properties = {
        mode: {},
        error: { state: true },
    }

    static styles = [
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
    ]

    constructor() {
        super()
        this.error = ''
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
                this.error = await response.text()
                return
            }

            emit(this, 'entered')
        } catch (error) {
            this.error = `Cannot reach Slate: ${error.message}`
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

    renderPassword(name, label, autocomplete) {
        return html`<input name=${name} type="password" placeholder=${label} autocomplete=${autocomplete} required />`
    }
}

customElements.define('auth-form', AuthForm)
