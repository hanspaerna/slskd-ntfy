# slskd-ntfy

Very simple Go server that accepts events on `/webhook` url path, 
and sends a notification to [ntfy](https://ntfy.sh/) service.

Currently only supports `PrivateMessageReceived` event and by default listens on `:3210` port.

### Configuration
Configuration done purely via environment variables

| Env var | Example | Required |
| --- | --- | --- |
| `NTFY_URL` | ntfy.sh/very-important-topic | yep |
| `NTFY_PRIORITY` | [high](https://docs.ntfy.sh/publish/#message-priority) | nada |
| `NTFY_TAGS` | [warning,message](https://docs.ntfy.sh/publish/#tags-emojis) | nada |
| `ADDR` | :3210 | nada |

### Slskd Integration
You need to add into [`slskd.yml`](https://github.com/slskd/slskd/blob/master/docs/config.md#yaml-configuration-file) these lines below:
```yaml
integration:
  webhooks:
    ntfy:
      on:
        - PrivateMessageReceived
      call:
        url: http://localhost:3210/webhook
```

### Docker Compose Example
I host slskd in Docker. If you too, then you too, you can add slskd-ntfy as compose service:
```yaml
services:
  # ... slskd defined here
  slskd-ntfy:
    build:
      context: slskd-ntfy # assuming you have cloned this repo into slskd-ntfy folder
    restart: unless-stopped
    environment:
      NTFY_URL: ntfy.sh/your-awesome-topic
      NTFY_TAGS: postbox
```
P.S. Don't forget to change url from `localhost` to `slskd-ntfy`
