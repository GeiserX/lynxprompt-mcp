FROM node:24.24.0-alpine3.25@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f
LABEL io.modelcontextprotocol.server.name="io.github.GeiserX/lynxprompt-mcp"
COPY package.json index.js /app/
USER 65532:65532
ENTRYPOINT ["node", "/app/index.js"]
