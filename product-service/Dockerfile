# Gunakan base image Node.js
FROM node:20-alpine

# Buat direktori kerja
WORKDIR /usr/src/app

# Copy package file
COPY package*.json ./

# Install dependencies
RUN npm install

# Copy semua source code
COPY . .

# Ekspos port aplikasi
EXPOSE 8001

# Jalankan NestJS
CMD ["npm", "run", "start:dev"]
