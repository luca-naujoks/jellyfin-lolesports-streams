import {createEffect, createMemo, createSignal, createStore, For, onSettled, Show} from "solid-js";
import "./channelForm.css";
import {jellyTvAPI} from "../../src/lib/api/client";
import {IChannel, ILeague} from "../../src/interfaces";
import {FormHeader, FormIconSection, FormTextInput} from "./components";

interface ChannelFormProps {
    channel?: IChannel;
    onSave: (channel: IChannel) => Promise<void>;
    onClose: () => void;
}

export function ChannelForm(props: ChannelFormProps) {
    const isEditing = () => props.channel !== undefined;
    const [saving, setSaving] = createSignal(false);
    const [error, setError] = createSignal("");

    const leagues = createMemo(() => jellyTvAPI.getLeagues())
    const channelProvider = createMemo(() => jellyTvAPI.getChannelProvider())

    const [channel, setChannel] = createStore<IChannel>(props.channel ?? {
        id: "",
        name: "",
        provider: "",
        language: "",
        leagues: [],
        icon_url: "",
    })

    function toggleLeague(league: ILeague) {
        setChannel((s) => {
            const leagues = s.leagues ?? [];

            s.leagues = leagues.some(l => l.id === league.id)
                ? leagues.filter(l => l.id !== league.id)
                : [...leagues, league]
        })
    }

    async function handleSubmit(event: SubmitEvent) {
        event.preventDefault();

        if (!channel.id.trim() || !channel.name.trim()) {
            setError("Channel ID and name are required.");
            return;
        }

        setSaving(true);
        setError("");

        try {
            await props.onSave(channel);
        } catch (err) {
            setError(
                err instanceof Error ? err.message : "Failed to save channel."
            );
        } finally {
            setSaving(false);
        }
    }

    function closeOnOutsideClick(event: MouseEvent) {
        if (event.target === event.currentTarget) {
            props.onClose();
        }
    }

    createEffect(
        () => channel.id.trim(),

        (id: string) => {
            if (!isEditing()) {
                return
            }

            setError("")

            if (!id) return

            const controller = new AbortController()

            const timer = setTimeout(async () => {
                try {
                    const twInfo = await jellyTvAPI.getTwitchChannel(id)

                    if (controller.signal.aborted || channel.id.trim() !== id) return;

                    setChannel((s) => {
                        s.name = twInfo.display_name
                        s.icon_url = twInfo.profile_image_url
                    })
                } catch (error) {
                    if (controller.signal.aborted) return;
                }
            }, 750);

            return () => {
                clearTimeout(timer);
                controller.abort();
            }
        }
    )

    onSettled(() => {
        if (!isEditing()) {
            setChannel((s) => {
                s.provider = channelProvider()[0]
                s.language = "en"
            })
        }
    })

    return (
        <div class="channel-modal" onClick={closeOnOutsideClick}>
            <div
                class="channel-modal__content"
                role="dialog"
                aria-modal="true"
                aria-labelledby="channel-form-title"
            >
                <div class="channel-modal__header">
                    <FormHeader isEditing={isEditing} onClose={props.onClose}/>
                </div>

                <form onSubmit={handleSubmit} class="channel-form">
                    <div class="channel-form__row">
                        <FormTextInput
                            fieldName={"Channel ID"}
                            value={channel.id}
                            onInput={(v) => setChannel((s) => {
                                s.id = v
                            })}
                            disabled={isEditing()}
                            placeholder="riotgames"
                        />
                        <FormTextInput
                            fieldName={"Display Name"}
                            value={channel.name}
                            onInput={(v) => setChannel((s) => {
                                s.name = v
                            })}
                            placeholder="Riot Games"
                        />
                    </div>

                    <div class="channel-form__row">
                        <label>
                            Provider
                            <select
                                value={channel.provider}
                                onChange={(event) => setChannel((s) => {
                                    s.provider = event.currentTarget.value
                                })}
                                disabled={isEditing()}
                            >
                                <For each={channelProvider()}>
                                    {(option, index) =>
                                        <option value={option}
                                                defaultSelected={!isEditing() && index() == 0}>{option}
                                        </option>}
                                </For>
                            </select>
                        </label>

                        <FormTextInput
                            fieldName={"Language"}
                            value={channel.language}
                            onInput={(v) => setChannel((s) => {
                                s.language = v
                            })}
                            required
                            placeholder="English"
                        />
                    </div>

                    <FormIconSection
                        channel_id={channel.id}
                        icon_url={channel.icon_url}
                        onInput={(v) => setChannel((s) => {
                            s.icon_url = v
                        })}/>

                    <Show when={channel.provider == "LoL-Esports"}>
                        <div class="channel-form__leagues">
                            <h3>Assigned leagues</h3>
                            <p>Select leagues usually broadcasted by this channel</p>

                            <div class="channel-form__league-list">
                                <For each={leagues()}>
                                    {(league) => (
                                        <label class="channel-form__league">
                                            <input
                                                type="checkbox"
                                                checked={channel.leagues?.some(l => l.id === league.id) ?? false}
                                                onChange={() => toggleLeague(league)}
                                            />
                                            <span>{league.name}</span>
                                            <span class="channel-form__league-region">
                                          {league.region}
                                        </span>
                                        </label>
                                    )}
                                </For>
                            </div>
                        </div>
                    </Show>

                    <Show when={error()}>
                        <p class="channel-form__error" role="alert">
                            {error()}
                        </p>
                    </Show>

                    <div class="channel-form__actions">
                        <button
                            type="button"
                            class="channel-form__cancel"
                            onClick={props.onClose}
                        >
                            Cancel
                        </button>

                        <button
                            type="submit"
                            class="channel-form__save"
                            disabled={saving()}
                        >
                            {saving()
                                ? "Saving..."
                                : isEditing()
                                    ? "Save changes"
                                    : "Create channel"}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}