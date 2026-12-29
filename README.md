# Winston Wolf
 
Small AI agent project in Go

![I'm Winston Wolf. I solve problems.](./winstonwolf.gif)

## Configuration

As of now configuration is done using environment variables

- `OPENAI_API_KEY` (unset by default) - OpenAI compatable providers API key
- `OPENAI_BASE_URL` (default `http://localhost:11434/v1/`) - OpenAI compatable endpoint e.g. `https://api.openai.com/v1/`, `https://generativelanguage.googleapis.com/v1beta/openai/`
- `AGENT_LLM` (default `gemma4:e2b`) - large language model to use e.g. `gpt-6-luna`
- `AGENT_EFFORT` (default `low`) - agent reasoning effort
- `DEBUG` (default `false`) - turn on debug logging

## Todo

- Make it headless http server
- Add MCP support
- Add support of agent files and skills
- Provide user and environment information in LLM context
