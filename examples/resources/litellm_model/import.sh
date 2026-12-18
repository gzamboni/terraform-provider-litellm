#!/bin/sh
# The id is model_info.id: the one set in the configuration, or the UUID LiteLLM generated for a model added in its UI.
# The parameters are not read back, so the first apply sends the configured ones.
terraform import litellm_model.example_model <model_info.id>
