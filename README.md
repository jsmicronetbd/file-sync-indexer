# File Sync Indexer

## Overview

The application uses importers to pull the info from salesforce and pollers to broadcast the changes.

The importers are pulling:
- Clients (=parties)
- Intakes
- Matters
- Folder Structures
- Files

The available pollers:
- Client updates: mark related matters/intakes as "updated".
- Intake matters: when intake is related to matter it is moved into the matter folder.
- Folder updates: create/update matter/intake main folders. 
- Folder Structure updates: create subfolders in matter/intake main folders.
- File updates: scan for the new files and send download requests. 

Each importer is configured separately:
- run every S seconds
- take up to H hours time range not exceeding NOW
- in case time range is less than M minutes we skip.

Polls happen every T seconds, all pollers are executed consequently. 

## Development

### Install Husky

Commit linters and other automations are enabled using `husky`.
Enable it in the repo by running:

```
yarn install
yarn husky
```

### Install `golangci-lint`

Use [`golangci-lint`](https://golangci-lint.run/welcome/install/#other-ci).
You should have it installed on your local machine, then run `make lint` to see the review results.

### Prerequisites

1. The app requires `postgres:16` database. 

It is shipped with the app in `docker-compose.yml`. For local development purposes you may want to do either:
- add `services.db.ports` to `docker-compose.yml` and use `docker compose up -d --build --no-deps db`
- run a standalone postgres container, for more info https://hub.docker.com/_/postgres:
```
docker run --name some-postgres -e POSTGRES_PASSWORD=mysecretpassword -d postgres
```

2. The app is using private repos, pull them:

```bash
# Private repo
export GOPRIVATE=github.com/micronetbd

# Download private packages
go get github.com/micronetbd/logger-golang@v1.2.1
go get github.com/micronetbd/rabbitmq-golang/v3@v3.0.2
go get github.com/micronetbd/salesforce-golang@v1.1.1

go mod download
```

### Configuration

Copy `.env.example` to `.env`

- NOTE: `APP_ENV` should not be `production` on local
- NOTE: You can limit the enabled application importers and pollers using `ENABLE_*` flags. A non-blank value is considered truthy.


### Running the application (localhost)

```
make run
```

### Making the database schema changes

The application is using auto-migrations so database schema changes are applied on the app startup.

Follow the below procedure for safe database updates development.

1. Create the stub file

```
# %NAME is a name of your update, e.g. `change_column_x`
make migrate-new NAME=%NAME
```

2. Update the newly generated file with your change.

WARNING: Validate the change you made is reversible:

3. Try applying it
```
make migrate-up
```

4. Try reverting it and applying it again
```
make migrate-down
make migrate-up
```

### Running the application (docker, production)

1. You'd need to [configure](#configuration) the application first.
2. To access private repos in docker build you will need the classic github token.

In the below examples it is stored in `GITHUB_TOKEN` env variable.

To set it execute:
```bash
# macos / linux
export GITHUB_TOKEN=ghp_...

# windows
# set GITHUB_TOKEN=ghp_...
```

3. Run the below command:
```
docker compose up -d
```