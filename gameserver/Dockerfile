# Lightweight Ubuntu base
FROM ubuntu:22.04

# Prevent interactive prompts
ENV DEBIAN_FRONTEND=noninteractive

# Install Unity runtime dependencies
RUN apt-get update && apt-get install -y \
    ca-certificates \
    libglib2.0-0 \
    libstdc++6 \
    libgcc-s1 \
    libcurl4 \
    libssl3 \
    libatomic1 \
    libc6 \
    libzstd1 \
    liblz4-1 \
    && rm -rf /var/lib/apt/lists/*

# Create working directory
WORKDIR /app

# Copy Unity server build
COPY . .

# Make server binary executable
RUN chmod +x server.x86_64

# Expose Mirror networking ports
# (Docker doesn't truly "open" ports, but documents them)
EXPOSE 7000-8000/udp
EXPOSE 7000-8000/tcp

# Environment variables commonly used by Agones / Kubernetes
ENV UNITY_SERVER=1
ENV DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1

# Run Unity in headless mode
ENTRYPOINT ["./server.x86_64", \
            "-batchmode", \
            "-nographics", \
            "-logFile", "/dev/stdout"]
