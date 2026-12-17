# Tinypowers

A compact derivative of Jesse Vincent's MIT-licensed Superpowers v7.1.0 (522986d).
This branch replaces the upstream plugin collection with one Python 3.9+ module.
Use the original branch for upstream platforms and long-form reference skills.

Run `python tinypowers.py "fix failing tests"` or pipe a task on stdin.
Import `route(task)` in a prompt hook and append its nonempty result once.
Use `work=True` for assigned missions that need a fallback workflow.
The first matching mode wins. Override with `tinypowers review`, `debug`,
`speed`, `plan`, `build` or `verify` after the name. Say `skip tinypowers`
or set TINYPOWERS_OFF=1 to bypass. Only the first 8192 characters are matched.
Routing is heuristic. Guidance has no tool permissions and never executes task text.
Run `python -m unittest` to check routing.
