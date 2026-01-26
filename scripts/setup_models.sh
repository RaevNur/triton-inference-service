#!/bin/bash
set -e

# Create model repository directory
mkdir -p model_repository

# 1. Download Simple Identity Model (for connectivity test)
# This is often useful to just check if Triton is working without complex logic.
echo "Setting up 'simple' identity model..."
mkdir -p model_repository/simple/1
cat <<EOF > model_repository/simple/config.pbtxt
name: "simple"
platform: "tensorflow_graphdef"
max_batch_size: 8
input [
  {
    name: "INPUT0"
    data_type: TYPE_INT32
    dims: [ 16 ]
  },
  {
    name: "INPUT1"
    data_type: TYPE_INT32
    dims: [ 16 ]
  }
]
output [
  {
    name: "OUTPUT0"
    data_type: TYPE_INT32
    dims: [ 16 ]
  },
  {
    name: "OUTPUT1"
    data_type: TYPE_INT32
    dims: [ 16 ]
  }
]
EOF

# NOTE: Actual model files (model.graphdef) are missing for the 'simple' model above.
# It is better to download a real ONNX model that doesn't require backend-specific binary blobs if possible,
# OR use a python backend model which is just code.

# Let's use a Python backend "Add" model which is easiest to setup without binary downloads.
echo "Setting up Python 'add_sub' model..."
mkdir -p model_repository/add_sub/1
cat <<EOF > model_repository/add_sub/config.pbtxt
name: "add_sub"
backend: "python"
max_batch_size: 256
input [
  {
    name: "INPUT0"
    data_type: TYPE_FP32
    dims: [ -1 ]
  },
  {
    name: "INPUT1"
    data_type: TYPE_FP32
    dims: [ -1 ]
  }
]
output [
  {
    name: "OUTPUT0"
    data_type: TYPE_FP32
    dims: [ -1 ]
  },
  {
    name: "OUTPUT1"
    data_type: TYPE_FP32
    dims: [ -1 ]
  }
]
EOF

cat <<EOF > model_repository/add_sub/1/model.py
import triton_python_backend_utils as pb_utils
import numpy as np

class TritonPythonModel:
    def initialize(self, args):
        self.model_config = model_config = pb_utils.ModelConfig(args)

    def execute(self, requests):
        responses = []
        for request in requests:
            in_0 = pb_utils.get_input_tensor_by_name(request, "INPUT0")
            in_1 = pb_utils.get_input_tensor_by_name(request, "INPUT1")
            
            out_0, out_1 = (
                in_0.as_numpy() + in_1.as_numpy(),
                in_0.as_numpy() - in_1.as_numpy(),
            )
            
            out_tensor_0 = pb_utils.Tensor("OUTPUT0", out_0.astype(np.float32))
            out_tensor_1 = pb_utils.Tensor("OUTPUT1", out_1.astype(np.float32))
            
            responses.append(pb_utils.InferenceResponse([out_tensor_0, out_tensor_1]))
        return responses

    def finalize(self):
        print('Cleaning up...')
EOF

echo "Model repository setup complete. Python backend 'add_sub' model is ready."
echo "Note: For YOLO, you need to manually place 'yolov8n.onnx' (or similar) in model_repository/yolo/1/ and create config.pbtxt"
