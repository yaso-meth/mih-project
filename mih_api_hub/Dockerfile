# syntax=docker/dockerfile:1.7

#============== 1. Builder Stage ==================================================================
FROM python:3.12-slim AS builder

ENV PYTHONDONTWRITEBYTECODE=1 \
	PYTHONUNBUFFERED=1 \
	PIP_DISABLE_PIP_VERSION_CHECK=1

WORKDIR /build

RUN apt-get update && apt-get install -y --no-install-recommends \
	build-essential \
	gcc \
	libpq-dev \
	default-libmysqlclient-dev \
	pkg-config \
	&& rm -rf /var/lib/apt/lists/*

COPY requirements.txt ./
RUN --mount=type=cache,target=/root/.cache/pip \
	pip wheel --wheel-dir=/build/wheels -r requirements.txt

#============== 2. Runtime Stage ==================================================================
FROM python:3.12-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
	PYTHONUNBUFFERED=1 \
	PYTHONPATH=/app

WORKDIR /app

# Install runtime shared libraries only (no compilers)
RUN apt-get update && apt-get install -y --no-install-recommends \
	libpq5 \
	default-libmysqlclient-dev \
	curl \
	&& rm -rf /var/lib/apt/lists/*

# Install pre-built wheels from builder stage
COPY --from=builder /build/wheels /wheels
RUN pip install --no-cache-dir --no-index --find-links=/wheels /wheels/* \
	&& rm -rf /wheels

# Create a non-root user for security
RUN groupadd --system appgroup && useradd --system --gid appgroup --home-dir /app appuser

# Copy application code
COPY --chown=appuser:appgroup . ./

USER appuser

EXPOSE 80

# Healthcheck (adjust path if your health endpoint differs)
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
	CMD curl -f http://127.0.0.1:80/health || exit 1

# Run FastAPI on port 80 to match "127.0.0.1:8080:80" in docker-compose.yml
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "80", "--workers", "2"]
