# Base image
FROM node:18-alpine

WORKDIR /app

# Install dependencies (caching)
COPY package.json package-lock.json* ./
RUN npm install

# Copy source
COPY . .

# Build
RUN npm run build

# Start
EXPOSE 3000
CMD ["npm", "start"]
