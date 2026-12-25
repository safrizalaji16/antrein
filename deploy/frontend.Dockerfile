# Next.js server. Build context: frontend/. Needs BuildKit.
FROM node:24.24.0-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS build
ENV NEXT_TELEMETRY_DISABLED=1 COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# The compiler archive alone is over 40 MB, so slow connections need a long timeout.
RUN --mount=type=cache,target=/pnpm/store --mount=type=cache,target=/root/.cache/pnpm \
    pnpm install --frozen-lockfile --store-dir=/pnpm/store --fetch-timeout=900000 --fetch-retries=5
COPY . .
RUN node_modules/.bin/next build

FROM node:24.24.0-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
WORKDIR /app
COPY --from=build /src/.next/standalone ./
COPY --from=build /src/.next/static ./.next/static
COPY --from=build /src/public ./public
USER node
EXPOSE 3000
CMD ["node", "server.js"]
