FROM node:18-alpine

# Set working directory
WORKDIR /app

# Copy package.json files for dependency installation
COPY package.json yarn.lock ./
COPY packages/utils/package.json packages/utils/
COPY packages/order/package.json packages/order/
COPY packages/restaurant/package.json packages/restaurant/

# Install dependencies
RUN yarn install --frozen-lockfile

# Copy source code
COPY packages/utils/ packages/utils/
COPY packages/order/ packages/order/
COPY packages/restaurant/ packages/restaurant/

# Build (if needed in future)
# RUN yarn build

# Expose ports
EXPOSE 3000 50051

# Default command (will be overridden in docker-compose)
CMD ["echo", "Use docker-compose to run services"]