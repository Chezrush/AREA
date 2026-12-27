# syntax=docker/dockerfile:1
#
# Android build of the mobile client: an installable release APK, built in the pnpm workspace with
# the Android SDK, no account or cloud service needed. The context is the repository root:
#
#   docker build -f mobile/Dockerfile -t area-mobile-builder .
#
# Run through Compose with `make apk`, which copies the APK where the web container serves it.

# linux/amd64: the Android build tools and the Hermes compiler ship Linux binaries for x86-64 only.
FROM --platform=linux/amd64 node:26-bookworm AS build

RUN apt-get update \
 && apt-get install -y --no-install-recommends openjdk-17-jdk-headless unzip \
 && rm -rf /var/lib/apt/lists/*

ENV JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64 \
    ANDROID_HOME=/opt/android-sdk
ENV PATH=$ANDROID_HOME/cmdline-tools/latest/bin:$PATH

# Versions required by React Native 0.88 (react-native/gradle/libs.versions.toml).
ARG CMDLINE_TOOLS=17093898
RUN curl -fsSL -o /tmp/tools.zip \
      "https://dl.google.com/android/repository/commandlinetools-linux-${CMDLINE_TOOLS}_latest.zip" \
 && mkdir -p "$ANDROID_HOME/cmdline-tools" \
 && unzip -q /tmp/tools.zip -d /tmp \
 && mv /tmp/cmdline-tools "$ANDROID_HOME/cmdline-tools/latest" \
 && rm /tmp/tools.zip \
 && yes | sdkmanager --licenses > /dev/null \
 && sdkmanager "platform-tools" "platforms;android-37.0" "build-tools;37.0.0" \
      "ndk;27.1.12297006" "cmake;3.22.1" > /dev/null

WORKDIR /repo
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# Node 26 no longer ships corepack: install the pnpm version pinned in packageManager.
RUN npm install -g --no-fund "$(node -p "require('./package.json').packageManager")"

COPY mobile/package.json mobile/
COPY packages/api-client/package.json packages/api-client/
COPY packages/ui-native/package.json packages/ui-native/
COPY packages/ui-tokens/package.json packages/ui-tokens/
# "mobile..." also installs the workspace packages the app depends on (the API client and AREA UI).
RUN --mount=type=cache,id=pnpm-store,target=/pnpm-store \
    pnpm install --frozen-lockfile --filter "mobile..." --store-dir /pnpm-store

COPY packages/api-client/ packages/api-client/
COPY packages/ui-native/ packages/ui-native/
COPY packages/ui-tokens/ packages/ui-tokens/
COPY mobile/ mobile/

WORKDIR /repo/mobile
# The server address proposed at first launch. None by default: the app asks for it.
ARG EXPO_PUBLIC_SERVER_ADDRESS=
ENV EXPO_PUBLIC_SERVER_ADDRESS=$EXPO_PUBLIC_SERVER_ADDRESS
# The native project is generated from app.json, never committed (Continuous Native Generation).
RUN npx expo prebuild --platform android --clean --no-install
# arm64-v8a for phones and Apple silicon emulators, x86_64 for the other emulators.
RUN --mount=type=cache,id=gradle,target=/root/.gradle \
    cd android && ./gradlew assembleRelease --no-daemon \
      -PreactNativeArchitectures=arm64-v8a,x86_64

# Final image: the APK and a shell to copy it, nothing else.
FROM busybox:1.37
COPY --from=build /repo/mobile/android/app/build/outputs/apk/release/app-release.apk /apk/area.apk
CMD ["cp", "/apk/area.apk", "/out/area.apk"]
