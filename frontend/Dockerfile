# Menggunakan image resmi Node.js versi 20 Alpine
FROM node:20-alpine

# Membuat direktori kerja di dalam kontainer
WORKDIR /app

# Meng-copy file daftar library (package.json) lebih dulu
COPY package*.json ./

# Menginstall semua library React yang dibutuhkan
RUN npm install

# Meng-copy sisa kode React kamu
COPY . .

# Membuka port 3000
EXPOSE 5173

# Perintah untuk menjalankan React
CMD ["npm", "run", "dev"]