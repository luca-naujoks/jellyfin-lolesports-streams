# JellyTV-Bridge

This Software is a lightweight server to provide an IPTV integration for Twitch Live TV.
Specially League of Legends Esports with an integration for the official Leagues Schedule.
> [!IMPORTANT]
> ### AI Disclaimer
> Because I focused on the Backend integration of the application I didn't really gave a f*** about the Web UI 
> in versions below 1.0 therefore the components and App.tsx are AI generated.
>
> This will change in a later version when i have more interest in web development again.

## Sources

- esports-api.lolesports.com -> to retrieve event, schedule and team information
- twitch.tv -> twitch is the first provider integrated for channel streams.

## Getting Started

> [!NOTE]
> The Bridge is Configured through environment Variables.\
> The most important config is "ApplicationUrl" to tell Jellyfin where to ask for images and Live Streams

### Variables

| Variable         | Default                                                                          |
|------------------|----------------------------------------------------------------------------------|
| ApplicationUrl   | http://localhost:80                                                              |
| TwitchClientId   | kimne78kx3ncx6brgo4mv6wki5h1ko                                                   |
| TwitchUserAgent  | Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:157.0) Gecko/20100101 Firefox/157.0 |
| LolEsportsSecret | 0TvQnueqKa5mxJntVWt0w4LpLfEkrV1Ta8rQBb9Z                                         |
| LolEsportsApiUrl | https://esports-api.lolesports.com/persisted/gw                                  |

## Deploy via container image

```zsh
podman run ghcr.io/luca-naujoks/jellyfin-lolesports-streams -p 9090:80
```

## Deploy via Compose

```yml
jellyTv-Bridge:
  container_name: jellyTv-Bridge
  image: ghcr.io/luca-naujoks/jellyfin-lolesports-streams
  volumes:
    - ./<path to persistant storage>:/app/db
  restart: always
  ports:
    - "9000:80"
```