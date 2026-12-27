# The console: the `smooth` terminal app, served in the browser by ttyd.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY tui/ ./
RUN go mod download && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=0.1.0" -o /out/smooth .

FROM alpine/k8s:1.31.4 AS kubectl

FROM alpine:3.21
RUN apk add --no-cache ttyd tini && adduser -D -u 10001 smooth
COPY --from=kubectl /usr/bin/kubectl /usr/local/bin/kubectl
COPY --from=build /out/smooth /usr/local/bin/smooth
# The page is ttyd's own, with our tab icon and title swapped in.
COPY console/index.sh /tmp/index.sh
COPY icons/smooth-operator-16.png icons/smooth-operator-32.png icons/smooth-operator-64.png /tmp/icons/
RUN sh /tmp/index.sh /usr/share/smooth-index.html /tmp/icons/smooth-operator-16.png /tmp/icons/smooth-operator-32.png \
      /tmp/icons/smooth-operator-64.png && rm -r /tmp/index.sh /tmp/icons
USER smooth
ENV TERM=xterm-256color COLORTERM=truecolor
EXPOSE 7681
ENTRYPOINT ["/sbin/tini", "--"]
# One `smooth` process per browser tab. -W lets the visitor type.
CMD ["ttyd", "-p", "7681", "-W", "-m", "20", "-I", "/usr/share/smooth-index.html", \
     "-t", "fontSize=14", "-t", "disableLeaveAlert=true", "-t", "titleFixed=Smooth Operator", \
     "-t", "theme={\"background\":\"#0b0f17\",\"foreground\":\"#e5e7eb\",\"cursor\":\"#a78bfa\"}", \
     "smooth"]
