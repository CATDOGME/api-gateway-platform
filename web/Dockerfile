# --- build ---
FROM node:20-alpine AS build
WORKDIR /app

COPY package.json ./
# 如果你有 pnpm-lock.yaml，就一起 COPY，安装会更稳定
# COPY pnpm-lock.yaml ./
RUN corepack enable && corepack prepare pnpm@latest --activate

RUN pnpm install --frozen-lockfile=false

COPY . .
RUN pnpm build

# --- runtime ---
FROM node:20-alpine AS runtime
WORKDIR /app
RUN npm i -g serve@14.2.4
COPY --from=build /app/dist /app

EXPOSE 3000
CMD ["serve", "-s", "/app", "-l", "3000"]
