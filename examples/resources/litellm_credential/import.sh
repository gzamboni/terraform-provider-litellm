#!/bin/sh
# The id is the credential name. LiteLLM redacts the values, so they stay out of state and the first apply sends the
# configured ones.
terraform import litellm_credential.openrouter openrouter
