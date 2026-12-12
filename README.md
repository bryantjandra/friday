## How does Friday work?
![How Friday handles a request](docs/friday-flow.svg)

### A simple explanation of the sequence diagram

The step numbers below match the numbers in the diagram.

1. **You send a prompt**, e.g. `friday "mark the gym as done"`.
2. **Friday builds the system prompt**: instructions that tell the model who Friday is, today's date, and your timezone.
3. **The agent loop starts.** Friday sends the LLM one request containing:
   - the system prompt,
   - the tool definitions (each tool's name, description, and input schema),
   - the full conversation so far,
   - settings (model name, thinking disabled).

   The model is stateless: it remembers nothing between calls, so the whole conversation is sent again on every iteration.
4. **The LLM replies** with its content and a `stop_reason`. Friday adds the reply to the conversation, then checks the `stop_reason`:
   - `tool_use`: the model wants Friday to run one or more tools (steps 5–10).
   - `end_turn`: the model is finished (step 11).
5. **Friday finds the tool by name** in its tool registry, and the tool checks the arguments the model sent (required fields are present, dates are in the right format).
6. **If everything is valid, the tool runs SQL** against the SQLite database. Times are always stored in UTC for 2 reasons:
   - **Sorting and filtering work.** SQLite has no date type, so times are saved as text, and text is compared character by character. `2026-12-13T11:00:00Z` and `2026-12-13T19:00:00+08:00` are the same moment, but as text they don't match and they sort in a different order. When every stored time is in UTC, `ORDER BY due_at` and date-range filters give the right answer.
   - **One simple rule.** Store the times in UTC, but show it in local time. Times are converted only when they come in from the model, and when they're shown back.
7. **The database returns the rows.**
8. **The tool execution returns a `Result`** with three fields:
   - `Content`: the text the model will read,
   - `Data`: the same information as a Go value, kept for Friday's renderer and it's never sent to the model,
   - `IsError`: whether something went wrong.
9. **If something goes wrong** (an unknown tool, bad arguments, or a failure inside the tool), the `Result` is marked `IsError` with a message explaining the problem. Friday doesn't crash and the model reads the error and it can try again, for example with a corrected date.
10. **Friday adds the tool results to the conversation**, one `tool_result` per tool call, in a single message with `role: user`.
    - Each `tool_result` carries the `tool_use_id` of the call it answers, so the model knows which result belongs to which call.
    - The role is `user` because the API only has two sides: the model (`assistant`) and everything else (`user`).

    The loop then goes back to step 3 with now a longer conversation.
11. **When the `stop_reason` is `end_turn`**, Friday prints the model's final answer to you.

**Safety limits:** the loop runs at most 10 iterations, so we won't loop forever. If that cap is hit, or the call to the LLM fails, Friday stops with an error instead.
