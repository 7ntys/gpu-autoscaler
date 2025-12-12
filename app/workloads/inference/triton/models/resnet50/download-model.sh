#!/bin/bash
# Download ResNet-50 ONNX model from ONNX Model Zoo
# This script should be run before building the Docker image

set -e

MODEL_DIR="$(dirname "$0")/1"
MODEL_URL="https://github.com/onnx/models/raw/main/validated/vision/classification/resnet/model/resnet50-v2-7.onnx"
MODEL_FILE="$MODEL_DIR/model.onnx"

mkdir -p "$MODEL_DIR"

if [ -f "$MODEL_FILE" ]; then
    echo "Model already exists at $MODEL_FILE"
    exit 0
fi

echo "Downloading ResNet-50 ONNX model..."
curl -L -o "$MODEL_FILE" "$MODEL_URL"

echo "Model downloaded to $MODEL_FILE"
ls -lh "$MODEL_FILE"
