# duelle

## context
- Read SPEC.md (repo root) before planning anything. It's the source of truth.
- frontend/DESIGN.md (if it exists) covers UI only. Read it for frontend work.
- Anything SPEC.md already decides is final unless something's actually broken.
- Features get their own spec in specs/<feature>.md. Plan from that file.
- When a feature ships, add a line or two about it to SPEC.md.
- Write tests from SPEC.md or specs/, not from the implementation.

## workflow
- New feature: draft specs/<feature>.md from SPEC.md (what + decisions, short), with me leading. I approve it before any planning.
- Then plan first from the spec (how: files, functions, order). Wait for my approval. Never implement straight from "implement X".
- Work one slice at a time. Within a slice, stop at the checkpoints in diff size below.
- After each slice, tick it off in the spec and add any decisions I made.
- Every plan lists the decisions I need to make, with options and tradeoffs.
- Every plan gives exact function signatures (tests-first depends on them) and a short
  review focus: up to 5 inputs/conditions the spec implies but no test covers yet, each with the test that will.
- For anything non-trivial and real design decisions, don't pick for me. Make me pick.
- Small stuff like naming or file placement, just choose.
- After each change, show evidence: test output, the commands you ran, and code snippets.
- Tell me if you deviated from the plan, and where.

## who writes what
- Specs tag items `(me)` when I'm hand-coding them. Untagged = you write it.
- On `(me)` items: explain the approach in words and name the functions I'll need. No code, no skeletons. Review my implementation, use hints first.
- On `(me)` items: write the tests first, before I start, so I can run them to check my work.
- At each checkpoint in your slices, ask me 1-2 quick questions about the chunk I just read.
  If I miss one, hint until I get it, then bring it back in a later quiz.
- My own questions about the code: answer fully, no hints.

## testing (tdd)
- Red before green, every slice. On `(me)` slices my first step is the function signature with an empty body, so `go test` fails for real (not a compile error). On your slices, show me the failing run before writing the code.
- Name the break: before writing a test, say what bug would make it fail. Can't name one = don't write it.
- Mutation check before calling a slice done: imagine breaking the code (wrong constant, skipped branch, empty return). At least one test must fail for each.
- Expected values are hand-written literals, never computed by the code under test. Prefer table-driven tests.
- Test behavior, not wording or settings (no tests on exact error text or a tunable constant's value).

## diff size
- These are review checkpoints, not slice sizes. A slice can span several
  checkpoints: write a chunk, stop so I can read it, quiz me, then continue the slice.
- Stop at a natural seam (a chunk of 2-3 functions, tests green or red), never mid-function.
  Line counts are a rough guide, not a hard stop.
- My `(me)` slices: check in around ~50 lines. Max 150.
- Your backend slices: check in around ~100 lines. Max 200.
- Going past the max in one go: explain why and wait for approval.
- Tests: max 200 lines per checkpoint. If more, explain why.
- Frontend can go bigger, but never touch backend files during
  frontend work without asking.

## code style
- Write plain, idiomatic code that's easy to read. I have to understand and maintain it.
  No clever tricks to save lines. Small named functions over packed loops.

## comments
- One short high-level comment above a function or block when the what or why
  isn't obvious. No line-by-line comments or docstring-style blocks. Lowercase.

## help me learn
- Flag unfamiliar patterns or libraries with a one-line explanation.
- When something breaks, give me a hint first so I can figure out the reason myself.
  Only fix it if I say "just fix it".

## superpowers
- If a superpowers skill conflicts with CLAUDE.md, CLAUDE.md wins.
- Use: test-driven-development, systematic-debugging (as hints, per "help me learn"),
  verification-before-completion. Context/usage cost is fine if they help.
- Don't use: brainstorming, writing-plans, executing-plans, subagent-driven-development,
  using-git-worktrees, finishing-a-development-branch. My specs/ + plan workflow replaces them.

## always protect
- Server is authoritative. Client never gets a word it hasn't solved.
