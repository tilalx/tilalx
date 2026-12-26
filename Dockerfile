FROM node:26.15.0-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818 AS site

WORKDIR /app

RUN npm install -g corepack@0.36.0 && corepack enable

COPY package.json yarn.lock .yarnrc.yml ./
RUN yarn install --immutable

COPY public ./public
COPY app ./app
COPY next.config.ts tsconfig.json ./
COPY ReadMe.md Dockerfile Jenkinsfile .gitignore .dockerignore go.mod embed.go ./
COPY cmd ./cmd
COPY internal ./internal
COPY .github ./.github

# The server picks the .gz files up for clients that accept them.
RUN yarn build && find out -type f -size +1k -regex '.*\.\(html\|js\|css\|json\|svg\|txt\|ttf\)' -exec gzip -9 -k {} +

FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS server

WORKDIR /app

# Only what the server embeds, which is also what the site shows.
COPY --from=site /app/app ./app
COPY --from=site /app/cmd ./cmd
COPY --from=site /app/internal ./internal
COPY --from=site /app/public ./public
COPY --from=site /app/.github ./.github
COPY --from=site /app/.dockerignore /app/.gitignore /app/.yarnrc.yml /app/Dockerfile /app/embed.go /app/Jenkinsfile /app/go.mod /app/next.config.ts /app/package.json /app/ReadMe.md /app/tsconfig.json ./
RUN go test ./cmd/... ./internal/... && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /server ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

WORKDIR /app

COPY --from=server /server /server
COPY --from=site /app/out ./out

EXPOSE 3000

ENTRYPOINT ["/server"]
