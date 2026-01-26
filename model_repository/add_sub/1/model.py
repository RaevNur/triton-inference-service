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
