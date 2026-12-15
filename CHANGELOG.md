# Changelog

Versions follow `web/package.json`. History before 0.35.0 is in HANDOFF.md.

## [0.36.0] — 2026-12-15
### Added
- Fun-fact library in the parent dashboard: browse, search, hide, add, edit, import and export facts. Every fact needs a source. The 40 starter facts move to the server.
- Classroom profiles with a grade and subject list. A classroom screen shows only videos and facts for those subjects and grade.
- Classroom lessons: a teacher-paced list of approved videos and facts. Videos never start on their own.
- Fact cards: a classroom screen can step through up to 20 facts with Back and Next.
### Changed
- Ending facts now come from the library and respect the profile's grade and hidden facts. Any library subject can be an ending topic.

## [0.35.0] — 2026-12-15
### Added
- Set the dashboard's host address and port in `.env` (`FAMILYTV_BIND_ADDRESS`, `FAMILYTV_PORT`). See `.env.example`.
