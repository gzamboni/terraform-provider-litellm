#!/bin/sh
# The id is the hashed token LiteLLM reports; the token itself cannot be read back.
terraform import litellm_key.ci <hashed_token>
