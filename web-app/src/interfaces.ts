export interface IResponse<T = unknown> {
    success: boolean
    data?: T
    error?: ErrorInfo
}

export interface ErrorInfo {
    code: number
    message: string
}

export interface IChannel {
    id: string
    name: string
    provider: string
    leagues: ILeague[]
    language: string
    icon_url: string
}

export interface ILeague {
    id: string
    slug: string
    name: string
    region: string
    image: string
    priority: number
}

export interface ITwitchChannel {
    login: string
    display_name: string
    offline_image_url: string
    profile_image_url: string
    banner_image_url: string

}