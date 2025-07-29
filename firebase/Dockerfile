FROM node:20-alpine
ARG FIREBASE_VERSION=13.3.0
# Install necessary packages. openjdk11-jre is for the Firestore emulator itself.
RUN apk --no-cache add openjdk11-jre bash curl openssl gettext nano sudo && \
    npm cache clean --force && \
    npm i -g firebase-tools@$FIREBASE_VERSION

# Create a directory for Firebase configuration and data
WORKDIR /srv/firebase

# Copy the serve.sh script into the container
COPY serve.sh /usr/bin/
# Make the script executable
RUN chmod +x /usr/bin/serve.sh

# Entrypoint for the container
ENTRYPOINT ["/usr/bin/serve.sh"]