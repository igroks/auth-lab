FROM node:22-alpine as builder
USER root
WORKDIR /app
RUN apk update
RUN yarn global add @angular/cli
COPY package*.json ./
RUN npm install
EXPOSE 4200
