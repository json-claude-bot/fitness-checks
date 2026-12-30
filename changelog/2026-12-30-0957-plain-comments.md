### 2026.12.30.0957

> Every repo can run the `plain-comments` check.

- Feat: `plain-comments` fails when a comment cites an issue number, in any common language.
- Feat: it also fails when comments fill over a quarter of a code file.
- Test: both rules are proven on files that break them and files that keep them.
