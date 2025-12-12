# Triton Inference Server with pre-loaded models
# Multi-stage build for smaller final image

ARG TRITON_VERSION=24.01

FROM nvcr.io/nvidia/tritonserver:${TRITON_VERSION}-py3 AS base

# Create model repository structure
WORKDIR /models

# Copy model configurations
COPY models/ /models/

# Download models at build time (optional - can also mount at runtime)
# RUN bash /models/resnet50/download-model.sh

# Expose ports
# 8000: HTTP
# 8001: gRPC
# 8002: Metrics
EXPOSE 8000 8001 8002

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s --retries=3 \
    CMD curl -f http://localhost:8000/v2/health/ready || exit 1

# Start Triton with model repository
ENTRYPOINT ["tritonserver"]
CMD ["--model-repository=/models", "--strict-model-config=false", "--log-verbose=1"]
