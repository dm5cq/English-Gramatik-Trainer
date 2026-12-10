# TenseTrainer als Webseite (z. B. auf Proxmox mit Docker/Portainer)
FROM nginx:alpine
COPY index.html manifest.webmanifest sw.js /usr/share/nginx/html/
COPY icons /usr/share/nginx/html/icons
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
