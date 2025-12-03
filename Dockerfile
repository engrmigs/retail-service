# Start from golang base image
FROM sra-registry-ee.yondu.technology/cloud/sra-devops/pipeline-artifacts/docker-base-images/golang-stable:latest AS build-stage

# Add Maintainer Info
LABEL maintainer="Joshua Villahermosa <jvillahermosa@yondu.com>"

# Add local directory
ADD . /go/src

# Change working dir
WORKDIR /go/src

RUN go env -w GOPRIVATE=*
RUN git config --global url."https://gitlab+deploy-token-45:syFr7MsfvdsNDrCMMBrC@sra-git.yondu.technology".insteadOf "https://sra-git.yondu.technology"

# Get GO Dependencies
RUN go get -d -v .
RUN go install -v .

# Build app
RUN go build -o main .

# Deployment to ubuntu image
FROM sra-registry-ee.yondu.technology/cloud/sra-devops/pipeline-artifacts/docker-base-images/ubuntu22.04:latest

# RUN apt-get update; apt-get clean

# # Install necessary dependencies
# RUN apt-get install -y --fix-missing wget unzip libglib2.0-0 libnss3 libnspr4 libdbus-1-3 libatk1.0-0 libatk-bridge2.0-0 libcups2 libdrm2 libatspi2.0-0 libxcomposite1 libxdamage1 libxfixes3 libxrandr2 libgbm1 libxkbcommon0 libpango-1.0-0 libcairo2 libasound2

# # for x64
# RUN wget -O /tmp/chromium.zip "https://storage.googleapis.com/chromium-browser-snapshots/Linux_x64/1321438/chrome-linux.zip"

# # for arm64: for local testing using Mac silicon chip
# # RUN wget -O /tmp/chromium.zip "https://playwright.azureedge.net/builds/chromium/1124/chromium-linux-arm64.zip"

# # create folder for go-rod
# RUN mkdir -p ~/.cache/rod/browser

# # unzip to go rod browser source then rename to corresponding browser version
# RUN unzip -d ~/.cache/rod/browser /tmp/chromium.zip && mv ~/.cache/rod/browser/chrome-linux ~/.cache/rod/browser/chromium-1321438

# # Clean up the downloaded file
# RUN rm /tmp/chromium.zip

# Add storage/keys
RUN mkdir -p storage/

# Transfer build to ubuntu image
COPY --from=build-stage /go/src/storage/ storage/
COPY --from=build-stage /go/src/main .
COPY --from=build-stage /go/src/.env.dev .env

# RUN endpoint
CMD ["./main"]
