import "./channelCard.css";
import {For, Show} from "solid-js";
import {IChannel} from "../../src/interfaces";

interface ChannelCardProps {
    channel: IChannel;
    onEdit: (channel: IChannel) => void;
}

export function ChannelCard(props: ChannelCardProps) {
    return (
        <article class="channel-card">
            <header class="flex items-center gap-3">
                <div class="shrink-0 w-14 h-14 bg-[#34353e] overflow-hidden rounded-xl">
                    <img
                        src={props.channel.icon_url}
                        class={"w-full h-full object-contain"}
                        alt={`${props.channel.name} logo`}
                        loading="lazy"
                    />
                </div>

                <div class="flex-1">
                    <h3>{props.channel.name}</h3>
                    <span class="text-[#a1a1ad] uppercase">
                        {props.channel.provider}
                    </span>
                </div>

                <span class="py-1 px-2 bg-[#363740] text-[#c5c5d0] font-semibold tracking-tighter rounded-md">
                  {props.channel.language.toUpperCase()}
                </span>
            </header>

            <Show when={props.channel.leagues}>
                <div>
                    <p class="mb-2 text-[#898995]">
                        Assigned leagues
                    </p>

                    <div class="flex flex-wrap gap-2">
                        <Show when={props.channel.leagues?.length}
                              fallback={<span class="text-[#858590]">No leagues assigned</span>}>
                            <For each={props.channel.leagues}>
                                {(league) => (
                                    <span class="bg-[#383044] text-[#d4baf7] py-1 px-3 rounded-md">
                                    {league.name}
                                </span>
                                )}
                            </For>
                        </Show>
                    </div>
                </div>
            </Show>

            <button
                type="button"
                class="channel-card__edit bg-[#383041] hover:bg-[#4b3b5a] mt-auto"
                onClick={() => props.onEdit(props.channel)}
                aria-label={`Edit ${props.channel.name}`}
            >
                Edit channel
            </button>
        </article>
    );
}
