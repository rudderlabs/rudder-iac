# Use a lightweight base image with JDK
FROM eclipse-temurin:24-jdk@sha256:7493205ffe6caa8074fa8a06a276bb1c5ac41d3dd0fd43a0db66d7f776e80b3e

# Install Gradle
ENV GRADLE_VERSION=8.4
RUN apt-get update && \
    apt-get --no-install-recommends install -y curl unzip && \
    curl --proto "=https" --tlsv1.2 -sSf -L https://services.gradle.org/distributions/gradle-${GRADLE_VERSION}-bin.zip -o gradle.zip && \
    unzip gradle.zip && \
    mv gradle-${GRADLE_VERSION} /opt/gradle && \
    ln -s /opt/gradle/bin/gradle /usr/local/bin/gradle && \
    rm gradle.zip && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/* && \
    groupadd -r gradle && useradd -r -g gradle -m gradle

# Set work directory
WORKDIR /app

# Copy build files
COPY build.gradle.kts .
COPY settings.gradle.kts .
COPY gradle.properties .

# Copy run script
COPY run.sh .
RUN chmod +x run.sh && \
    chown -R gradle:gradle /app && \
    chown -R gradle:gradle /home/gradle

# Switch to non-root user for running the application
USER gradle

RUN gradle dependencies --no-daemon

# Run the application
CMD ["./run.sh"]
