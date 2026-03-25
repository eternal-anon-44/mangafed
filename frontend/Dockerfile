# Stage 1: Build the SvelteKit app
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build
RUN npm prune --production

# Stage 2: Run the production Node app
FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/build build/
COPY --from=builder /app/node_modules node_modules/
COPY package.json .

ENV PORT=5173
ENV NODE_ENV=production
EXPOSE 5173

CMD ["node", "build/index.js"]