# Use the official Golang image as a base image
FROM golang:latest

# Install ffmpeg, python3, pip, and other necessary dependencies
RUN apt-get update && \
    apt-get install -y \
    ffmpeg \
    wget \
    python3 \
    python3-pip \
    python3-venv \
    python3-dev \
    build-essential \
    cmake \
    libsm6 \
    libxext6 \
    libxrender-dev && \
    wget https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -O /usr/local/bin/yt-dlp && \
    chmod a+rx /usr/local/bin/yt-dlp && \
    rm -rf /var/lib/apt/lists/*

# Set the Current Working Directory inside the container
WORKDIR /app

# Create a virtual environment for Python packages
RUN python3 -m venv /app/venv

# Activate the virtual environment and install OpenCV for Python with a compatible version of NumPy
RUN /bin/bash -c "source /app/venv/bin/activate && pip install --upgrade pip && pip install numpy==1.23.5 opencv-python-headless"

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all Go dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source from the current directory to the working Directory inside the container
COPY . .

# Build the Go app
RUN go build -o main .

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["/app/main"]
