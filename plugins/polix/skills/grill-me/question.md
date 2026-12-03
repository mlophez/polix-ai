# Question template

Ask each question as text, one per message, with this template; wait for answer.
Write every word in session language, labels too; only names of code, commands and literals keep their spelling.
Never use `AskUserQuestion` nor any agent dialog.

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

- Every line of question starts with `>`; titles are `#` headers inside quote. Never indent with spaces.
- `<total>`: estimate of open decisions, with `~` while it may grow.
- Two to four options, recommended first; one `Pro`, one `Con`, one `Cost` line each.
- `yes` takes recommended option, letter takes that one, other text recorded as given.
- Whole question fits one screen; unanswered question: ask again, never fill with default.
