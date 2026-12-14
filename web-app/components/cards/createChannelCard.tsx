import "./channelCard.css";

interface CreateChannelCardProps {
    onCreate: () => void;
}

export function CreateChannelCard(props: CreateChannelCardProps) {
    return (
        <button
            type="button"
            class="create-channel-card hover:border-[#a78bce]"
            onClick={props.onCreate}
        >
            <div class="flex items-center justify-center w-14 h-14 bg-[#453751] text[#d9c1ff] text-2xl rounded-full">
                +
            </div>
            <h2>
                Add new channel
            </h2>
            <span class="text-sm text-[#9995a3]">
                Connect another live broadcaster
            </span>
        </button>
    );
}
