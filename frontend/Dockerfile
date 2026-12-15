FROM node:22.23.5-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npm run build

FROM caddy:2-alpine@sha256:003a97808e781aa9f7e75cc2f43d34d461099031faf5e20faefb9f61126836f0
RUN mkdir -p /data/caddy /config/caddy && chown -R 10000:10000 /data /config
COPY --from=build /src/dist /srv
USER 10000:10000
