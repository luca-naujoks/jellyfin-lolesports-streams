import {IChannel, ILeague, IResponse, ITwitchChannel} from "../../interfaces";

export class APIError extends Error {
    constructor(
        public readonly code: number,
        message: string,
        public readonly status: number,
    ) {
        super(message);
        this.name = "ApiError"
    }
}

export const api = {
    get: <T>(endpoint: string, options?: RequestInit) =>
        apiRequest<T>(endpoint, {
            ...options,
            method: "GET",
        }),

    post: <T>(endpoint: string, body: unknown) =>
        apiRequest<T>(endpoint, {
            method: "POST",
            body: JSON.stringify(body),
        }),

    put: <T>(endpoint: string, body: unknown) =>
        apiRequest<T>(endpoint, {
            method: "PUT",
            body: JSON.stringify(body),
        }),

    patch: <T>(endpoint: string, body: unknown) =>
        apiRequest<T>(endpoint, {
            method: "PATCH",
            body: JSON.stringify(body),
        }),

    delete: <T>(endpoint: string) =>
        apiRequest<T>(endpoint, {
            method: "DELETE",
        }),
}

async function apiRequest<T>(endpoint: string, options: RequestInit = {},): Promise<T> {
    const headers = new Headers(options.headers)

    if (options.body != null && !(options.body instanceof FormData)) {
        headers.set("Content-Type", "application/json")
    }

    headers.set("Accept", "application/json")

    const req = await fetch(`/api${endpoint}`, {...options, headers})

    let res: IResponse<T>

    try {
        res = await req.json() as IResponse<T>
    } catch (e) {
        throw new APIError(-1, "Invalid API Response", req.status)
    }

    if (!req.ok || !res.success) {
        throw new APIError(
            req.status,
            res.error?.message || "Unknown API error",
            req.status
        )
    }

    return res.data as T
}

export const jellyTvAPI = {
    getLeagues: () =>
        api.get<ILeague[]>("/leagues"),
    getChannelProvider: () =>
        api.get<string[]>("/channel-provider"),
    getTwitchChannel: (login: string) => api.get<ITwitchChannel>(`/twitch/channels/${login}`),

    getChannels: () =>
        api.get<IChannel[]>("/channels"),
    getChannelById: (id: string) =>
        api.get<IChannel[]>(`/channels/${id}`),
    createChannel: (channel: IChannel) => api.post<IChannel>("/channels", channel),
    updateChannel: (channel: IChannel) => api.put<IChannel>(`/channels/${channel.id}`, channel),
    deleteChannel: (id: string) => api.delete<void>(`/channels/${id}`)
}