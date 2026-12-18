import {Show} from "solid-js";

export function FormHeader(props: { isEditing: () => boolean, onClose: () => void }) {
    return (
        <>
            <div>
                <h2 id="channel-form-title">
                    {props.isEditing() ? "Edit channel" : "Create channel"}
                </h2>
                <p>Configure your live TV broadcaster</p>
            </div>

            <button
                type="button"
                class="channel-modal__close"
                onClick={props.onClose}
                aria-label="Close"
            >
                ×
            </button>
        </>
    )
}

export function FormTextInput(props: {
    fieldName: string
    value: string,
    onInput: (value: string) => void
    disabled?: boolean,
    placeholder?: string
    required?: boolean
}) {
    return (
        <label>
            {props.fieldName}
            <input
                value={props.value}
                onInput={(event) => props.onInput(event.currentTarget.value)}
                disabled={props.disabled}
                required={props.required}
                placeholder={props.placeholder}
            />
        </label>
    )
}

export function FormIconSection(props: {
    channel_id: string
    icon_url: string,
    onInput: (value: string) => void
}) {
    return (
        <>
            <label>
                Channel logo URL
                <div class={"flex gap-2"}>
                    <input
                        type="url"
                        value={props.icon_url}
                        onInput={(event) => props.onInput(event.target.value)}
                        placeholder="https://example.com/logo.png"
                        required
                    />
                </div>
            </label>

            <Show when={props.icon_url}>
                <div class="channel-form__preview">
                    <img
                        src={props.icon_url}
                        alt="Channel logo preview"
                    />
                </div>
            </Show>
        </>
    )
}