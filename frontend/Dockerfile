# Build the dashboard
FROM node:24-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Serve it with nginx (non-root) and proxy /api to the operator
FROM nginxinc/nginx-unprivileged:1.27-alpine
ENV API_UPSTREAM=kubemedic-controller-manager-api-service:8080
COPY nginx/default.conf.template /etc/nginx/templates/default.conf.template
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 8080
