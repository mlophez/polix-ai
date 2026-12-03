# Question template

Ask every question to the user as text, one per message, with this template, and wait for the answer.
Write every word in the language of the session, the labels too; only the names of the code, commands and
literals keep their spelling.
Never use `AskUserQuestion` nor any dialog of the agent.

```markdown
> # `[Q<n> OF <total>]` `[WHAT|HOW]` <TITLE OF THE DECISION>
>
> <What you are deciding and why it matters, in one or two sentences that read without the rest of the chat.>
> <Optional: the fact it rests on, with its `file:line`, in one line.>
>
> # - `[A]` <recommended option> · (_Recommended_)
>
> <What the option is and how the change behaves with it: what the user sees, what the code does, in two or three
> sentences.>
>
> - **Pro:** <what it gains>
> - **Con:** <what it costs>
> - **Cost:** effort <low|medium|high> · risk <low|medium|high> · tests <the tests it needs, or none>
>
> # - `[B]` <option>
>
> <What the option is and how the change behaves with it, in two or three sentences.>
>
> - **Pro:** <what it gains>
> - **Con:** <what it costs>
> - **Cost:** effort <low|medium|high> · risk <low|medium|high> · tests <the tests it needs, or none>
>
> `→` **A**, <the reason of the recommendation in a few words>. Reply `yes`, a letter or your own answer.
```

## Rules

- Every line of the question starts with `>`; titles are `#` headers inside the quote. Never indent with spaces.
- `<total>` is the estimate of open decisions, with `~` while it may grow.
- A confirmation has no number nor kind: `` > # `[CONFIRM]` <TITLE> ``, and says what is just above it.
- Two to four options, the recommended first; one `Pro`, one `Con` and one `Cost` line each (a confirmation drops `Cost`).
- `yes` takes the recommended option, a letter takes that one, any other text is recorded as given.
- The whole question fits in one screen; an unanswered question is asked again, never filled with a default.
