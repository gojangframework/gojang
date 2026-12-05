Unreleased
- Build, run, test, migrate, and seed Gojang without a C compiler using modernc.org/sqlite.
- Bootstrap new SQLite and PostgreSQL databases with Ent or matching versioned SQL migrations.

v0.3.3 - 11/1/2026
- Bump golang.org/x/crypto from 0.42.0 to 0.52.0

v0.3.2 - 6/29/2026
- Google Analytics and reCAPTCHA integration
- Bug fix: admin site workspace showing related records correctly

v0.3.1 - 6/26/2026
- Email verification for new registration
- Forgot / reset password process implemented with email verifcation
- AWS SES email implementation 

v0.3 - 6/22/2026
- New file structure - app base folder - app dev files and gojang framework files separated
- New Airtable like admin site - all data model automatically ported - no more manual data model registry for admin site
- Docs updated to match the new file structure
- Gojang skills added - AI native framework - Gojang as a starting template for AI agents - start with comprehensive and secure boilerplate and save time and tokens
- addPage and addModel automations removed
- Ent schema files moved to more easily accessible location (app/schema)

v0.2 - 6/16/2026
- include view templates in builds
- email queueing
- Add upload hardening helpers
- csp-options
- rendering primitives

v0.1.4 - 10/26/2025
- UUID is used for data schema id
- bug fix: /users limited to privileged users

v0.1.3 - 10/21/2025
- admin panel update: data list pagination
- admin panel update: user management improvement

v0.1.1 - 10/18/2025
- Password complexity requirement improved
- Auth rate limiter enhanced
- New docs created

v0.1.0 - 10/15/2025
- Moved to new public repo from private dev repo
- Initial public release
