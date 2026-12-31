# monkey

Monkey Programming Language (from "Writing an Interpreter in Go" book).

Separate statements with newlines, not semicolons. A line can continue after
an operator or an opening delimiter. In multiline argument and parameter
lists, arrays, and hashes, leave a trailing comma before a closing delimiter
on its own line. Write `} else {`, `} catch (err) {`, and `} finally {` on one line.

A `finally` block runs even when `try` or `catch` returns or raises an error.
`return` is not allowed inside `finally`; a function defined there may still
return from its own body.
