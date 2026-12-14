import {createMemo, createSignal, For, Loading, refresh, Show,} from "solid-js";

import "./App.css";

import {IChannel} from "./interfaces";
import {jellyTvAPI} from "./lib/api/client";
import {ChannelCard} from "../components/cards/channelCard";
import {CreateChannelCard} from "../components/cards/createChannelCard";
import {ChannelForm} from "../components/form/channelForm";

export default function App() {
    const channels = createMemo(() => jellyTvAPI.getChannels())

    const [formOpen, setFormOpen] = createSignal(false);
    const [editingChannel, setEditingChannel] =
        createSignal<IChannel | undefined>(undefined);

    function onEdit(channel: IChannel) {
        setEditingChannel(channel);
        setFormOpen(true);
    }

    function onCreate() {
        setEditingChannel(undefined);
        setFormOpen(true);
    }

    function closeForm() {
        setFormOpen(false);
        setEditingChannel(undefined);
    }

    async function saveChannel(channel: IChannel) {
        const editing = editingChannel() !== undefined;

        editing ? await jellyTvAPI.updateChannel(channel) : await jellyTvAPI.createChannel(channel)

        await refresh(channels)
        closeForm();
    }

    return (
        <main class="flex bg-[#282c34] min-h-screen text-white">
            <section class="channels-page">
                <h1 class={"text-4xl font-semibold my-4"}>Jellyfin LoL Esports Bridge</h1>

                <div id={"header"} class="flex justify-between items-center gap-4 mb-6">
                    <div>
                        <h2 class={"text-2xl font-semibold mb-1"}>Channels</h2>
                        <span class={"text-[#a1a1ad]"}>Manage your live TV broadcasters</span>
                    </div>

                    <span>{channels()?.length} channels</span>
                </div>

                <div class="channels-grid">
                    <Loading on={channels()}>
                        <For each={channels()}>
                            {(channel) => (
                                <ChannelCard
                                    channel={channel}
                                    onEdit={onEdit}
                                />
                            )}
                        </For>
                        <CreateChannelCard onCreate={onCreate}/>
                    </Loading>
                </div>
            </section>

            <Show when={formOpen()}>
                <ChannelForm
                    channel={editingChannel()}
                    onSave={saveChannel}
                    onClose={closeForm}
                />
            </Show>
        </main>
    );
}
