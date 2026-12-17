# Docker installed as a Snap (Ubuntu)

Montessori runs its API container with `no-new-privileges`, so a process inside it can never gain more rights than it started with. Docker installed from Docker's own apt repository runs Montessori as is.

Docker installed as a Snap (`snap install docker`) runs inside the Snap's own AppArmor confinement. When it starts a container, it also tries to switch the container to Docker's `docker-default` AppArmor profile. `no-new-privileges` can block that switch, and the API container then fails to start with an "operation not permitted" or AppArmor error. This was seen on LukerPlus (issue #3).

## Check which Docker you have

```sh
snap list docker 2>/dev/null && echo "Snap Docker" || echo "Not the Snap"
```

## Option 1 (preferred): use Docker's own packages

Remove the Snap and install Docker Engine from Docker's apt repository by following Docker's "Install Docker Engine on Ubuntu" page. Montessori needs no changes. Your media folder and `.env` stay as they are; Montessori's database lives in a Docker volume, so take a backup first (see `BACKUPS.md`) and restore it after reinstalling.

## Option 2: keep the Snap and add the Snap override

```sh
docker compose -f compose.yaml -f compose.snap.yaml up -d
```

`compose.snap.yaml` changes one thing, for the API container only: Docker skips the switch to `docker-default`. The container keeps `no-new-privileges`, runs as the unprivileged `montessori` user, and stays inside the Snap's own confinement. The database container is not changed.

To check that the override is in effect:

```sh
docker compose -f compose.yaml -f compose.snap.yaml config | grep -A3 security_opt
```

You should see both `no-new-privileges:true` and `apparmor=unconfined`.

This override has only been checked as a configuration here. It has not yet been run on a Snap Docker host, so treat it as the thing to try first on LukerPlus and report back on issue #3.
