# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.41.2] - 2027-01-02

### Fixed
- Security keys such as a YubiKey work on iPhones, whose login was refused because iOS sends an unrequested extra field (by @HB9HIL)
- The login page sends a user who is still logged in on to the app, e.g. when the app on the home screen of an iPhone starts there (by @HB9HIL)

## [0.41.1] - 2027-01-02

### Added
- Kiosk links: *Scroll whole rankings* shows all lines instead of the first 50 and lets large screens scroll, e.g. for a public live page; for existing links add `&scroll=on` (by @HB9HIL)

### Fixed
- A class of a classification without an age category, whose ranking stays empty, is refused when the classification is saved (by @HB9HIL)

## [0.41.0] - 2027-01-02

### Added
- Log in with a passkey or a FIDO2 security key such as a YubiKey alone, or after the password, which is no longer enough on its own then; an account has either passkeys or an authenticator app. Add and remove keys under *Account*. A new key is announced by mail; adding or removing one logs out the other devices (by @HB9HIL)
- Admins of a club need a second factor: after the login they set up a passkey or an authenticator app before they can do anything else. Under *Users → Roles* admins can require one for other roles too (off by default). API tokens stop working for a club while their owner lacks it. Operators can switch it off for admins with `STANDBLATT_ADMIN_2FA=false` (by @HB9HIL)

### Changed
- The login asks for the user name first and for the password on a second page; the passkey button is on the first one (by @HB9HIL)
- Setting up an authenticator app asks for the password and logs out the other devices, and the user is told by mail (by @HB9HIL)
- Admin panel: *Reset second factor* also logs the user out everywhere (by @HB9HIL)

### Removed
- Programme files and unsaved training sessions from before the rename (*Targetlog*) are no longer read (by @HB9HIL)

### Fixed
- My training: when the device cannot store a session typed offline, say so and keep the entry open instead of reporting it as saved and losing it (by @HB9HIL)
- Unexpected server errors no longer show database messages in the answer; their cause is in the server log now, where it was missing (by @HB9HIL)
- Results and their awards are saved together: a failure in between no longer loses the chosen award, and two attempts of a shooter saved at the same time get their awards right (by @HB9HIL)
- The CSV import of results saves all lines or none: a failure halfway no longer leaves a part behind, and lines that cannot be saved, such as an age category without a price, are listed with their number (by @HB9HIL)
- Mails wait in the database until they are sent: a restart no longer loses them, and when the mail server fails they are tried again for a day (by @HB9HIL)
- After a correction upwards the shooter gets the better award: the previous one stays only when somebody chose it or it was already handed out (by @HB9HIL)

### Chore
- Access to a club is checked in one place, which now refuses operations that declare no permission; the repeated checks in the handlers, which never refused anything, are gone and `docs/developer/architecture.md` tells who checks what (by @HB9HIL)
- The PDF library moved from GitHub to Codeberg: `codeberg.org/go-pdf/fpdf` v0.12.0 instead of v0.9.0; all documents look the same (by @HB9HIL)
- Tests for the sums of money in the reports, the lanes other clubs asked for, the values on forms and typing results in My training; `npm test` runs the frontend unit tests (by @HB9HIL)
- The operations and development documentation and the description of the API tokens in the API match the code again (by @HB9HIL)
- Removed two development packages the app does not use, `csstype` and `@lingui/conf` (by @HB9HIL)
- Dependency update (by @dependabot)

## [0.40.2] - 2027-01-02

### Added
- *Download everything* on *Statistics*: a ZIP with all registrations and results of the event, its rankings and reports, and the shooters of the club as CSV files (by @HB9HIL)
- *Statistics* counts the different shooters and shows them by club, with the number left without the club excluded from the club competition (by @HB9HIL)

### Fixed
- Helper links no longer ask for an event before they know which one, and show the staging banner (by @HB9HIL)
- Requests a browser gives up no longer count as server errors: no `ERROR` line, and status 499 in the audit log (by @HB9HIL)
- Pages opened during an update no longer miss scripts: the Helm chart keeps a browser on one pod (Traefik cookie `standblatt_pod`), and a missing script offers the reload at once (by @HB9HIL)
- A release no longer restarts the pods twice: the pod labels of the Helm chart leave out the chart version (by @HB9HIL)

## [0.40.1] - 2027-01-02

### Changed
- The shooter search of the dashboard stays visible at the top while scrolling, also for helpers (by @HB9HIL)

## [0.40.0] - 2027-01-02

### Added
- Reservations booked online are released once all announced shooters are finished; without announced shooters, each lane is released when a shooter of the club finishes on it. *Release lanes* in the menu of a reservation does it by hand, and the list shows when it happened (by @HB9HIL)

### Changed
- Online booked slots in a row on the same lanes show as one reservation or request, and the lane grid names the end of the last one; the line unfolds to the single slots (by @HB9HIL)

## [0.39.1] - 2027-01-02

### Fixed
- Wreath cards printed before the update to 0.39.0 ask before they print again too (by @HB9HIL)
- The server no longer logs `context deadline exceeded` on a restart while a print agent waits for a job, and stops without waiting for it (by @HB9HIL)

## [0.39.0] - 2027-01-02

### Added
- A wreath card that already went to the printer asks before it prints again and tells when it was printed, also on another device (by @HB9HIL)

### Changed
- On phones messages appear at the top instead of over the buttons at the bottom, and success messages leave after two seconds (by @HB9HIL)
- Light mode has more contrast: free, occupied and reserved lanes in clear colours, darker borders, checkboxes, switches and secondary text, and stronger chart colours (by @HB9HIL)

### Fixed
- A double click on a print button no longer prints twice (by @HB9HIL)

## [0.38.2] - 2027-01-02

### Changed
- Giving a waiting shooter a lane prints the lane sheet on save: *Print lane sheet* is offered next to *Save* and ticked by default (by @HB9HIL)
- *Print lane sheet* in a new registration is ticked once a lane is chosen; without a lane no sheet prints unless it is ticked by hand. Events without lanes keep it ticked from the start (by @HB9HIL)

## [0.38.1] - 2027-01-02

### Fixed
- The lane sheet and the result sheet print long event names in full again (by @HB9HIL)
- The lane sheet has a line to write the lane on again when none is assigned, and both sheets a dash for a missing license (by @HB9HIL)
- Today's curve on the dashboard ends at the current hour between midnight and one o'clock too, instead of dropping to zero an hour ahead (by @HB9HIL)

## [0.38.0] - 2027-01-01

### Added
- **Lane sheet and result sheet as print forms**: both print with built-in print forms that a club can copy and change, like the wreath card and the control strip. Forms of a registration have two new elements that list every programme, with barcodes or with results, and continue on another page when they are full (by @HB9HIL)

### Changed
- An event chooses the print forms of all its documents on one page, *Print forms* in its configuration, instead of in the modules (by @HB9HIL)

### Fixed
- The field list of the print form editor no longer runs under the sheet (by @HB9HIL)

## [0.37.1] - 2027-01-01

### Changed
- Helper links stop working when the event is closed and seven days after the last shooting day, or after their creation if that is later (by @HB9HIL)

### Fixed
- The rankings of an unknown event answer 404 instead of 500 (by @HB9HIL)

### Security
- An account whose email address is not confirmed can no longer be added to a club by that address, so nobody gets a role by signing up with somebody else's address; an invitation still works (by @HB9HIL)
- Five wrong passwords lock a user name only for the address they came from, so nobody can lock out somebody else; 50 from all addresses together lock it for everybody for 15 minutes (by @HB9HIL)
- The ranking behind the QR code of a result sheet no longer shows the shooter's license number, and birthday and license number in *My training* can be changed only five times a day, so nobody can find out a birthday by trial (by @HB9HIL)
- CSV files for spreadsheets no longer run text such as a club name starting with `=` as a formula (by @HB9HIL)
- The link to manage a booking request no longer tells whether its shooters and club are in the organizer's master data, which allowed finding out birthdays and licence numbers by trial; changes of a request are limited to 20 per hour (by @HB9HIL)
- Helper links can no longer read out the master data: scorers cannot search shooters, the other helpers need at least two characters, get at most 20 shooters and see no birthday or address in the search (by @HB9HIL)

## [0.37.0] - 2027-01-01

### Added
- The shooter search and the registration dialog show the lanes the shooter's club booked online for today, and the lane grid of the dialog highlights them (by @HB9HIL)

### Changed
- Club suggestions also find names with the words in another order (*Pistol Club Hilltown* for *Hilltown Pistol Club*) and clubs of the same place, e.g. when confirming a booking request (by @HB9HIL)
- Registering a shooter on a lane their own club booked online no longer asks whether to use the reserved lane (by @HB9HIL)

## [0.36.0] - 2027-01-01

### Added
- Charts in the statistics: shooters per day, registrations by time of day, distribution of the results with the average and the wreath limit, and revenue by programme (by @HB9HIL)
- The dashboard shows today's registrations per hour as a live curve (by @HB9HIL)

### Changed
- Long rankings and classifications show 50 shooters per page, a kiosk display the first 50 of each; the search still finds everyone (by @HB9HIL)
- The dashboard loads its completed registrations page by page (by @HB9HIL)
- Live updates reload a list at most every two seconds, so many results in a row no longer slow the pages down (by @HB9HIL)
- The server compresses its answers, which makes long lists about ten times smaller (by @HB9HIL)

### Fixed
- The labels of the key figures in the statistics and on the dashboard all start with a capital letter (by @HB9HIL)
- The club competition in the statistics no longer scrolls sideways on phones (by @HB9HIL)

### Chore
- Replaced the deprecated `{@const}` tags of Svelte with declaration tags (by @HB9HIL)
- Updated dependencies (by @dependabot)

## [0.35.0] - 2027-01-01

### Added
- The statistics show the number of shooters per shooting day, next to the registrations and the revenue (by @HB9HIL)

## [0.34.1] - 2026-12-31

### Changed
- The page behind the QR code of the result sheet shows the shooter's name and ranks together in a card (by @HB9HIL)

## [0.34.0] - 2026-12-31

### Added
- Ranking by QR code: a module that prints a QR code on the result sheet, leading the shooter to a public page with their name, license number, age category and rank and the ranking, provisional while the event runs and final once it is closed; the club can add a button to the ranking on its own website, also after closing; each programme chooses separately whether it shows there and on kiosk displays (by @HB9HIL)

## [0.33.4] - 2026-12-31

### Chore
- Updated dependencies (by @HB9HIL)
- The CI tests the newest print agent release against the server before it builds an image (by @HB9HIL)

## [0.33.3] - 2026-12-31

### Fixed
- Setting up the printers no longer loses unsaved changes when the page refreshes its printers every 10 seconds or another document is saved (by @HB9HIL)

## [0.33.2] - 2026-12-31

### Fixed
- The reservations page shows only the reservations between the first and last shooting day of the event instead of all of its range, and is read-only once the event is closed; before, reservations of the next event could be changed or deleted from a closed one (by @HB9HIL)

## [0.33.1] - 2026-12-30

### Fixed
- Existing classifications can be edited again: the editor ended on an error page when a switch was off, and saving was refused (by @HB9HIL)

## [0.33.0] - 2026-12-30

### Added
- Remote shooters: a module for clubs that shoot on their own range and send their results in; registered without a lane at the desk, on *Enter results* or with the column `remote` of the result import, listed under *Remote* on the dashboard and marked with an R in rankings, classifications, kiosk displays and PDF, and in a column of the CSV (by @HB9HIL)

### Fixed
- Long names in the ranking PDF are shortened with … instead of cut off, so the attempts and the multiplier behind them stay readable (by @HB9HIL)

## [0.32.1] - 2026-12-29

### Fixed
- Age categories follow the year of the last shooting day instead of the main day, as the SSV rule asks for events over the turn of the year; existing registrations keep their category (by @HB9HIL)

### Chore
- CI: the e2e tests run on three runners at once, the check of the help pages loads every page only once, and the Helm chart is only published when all tests passed (by @HB9HIL)
- Updated dependencies (by @HB9HIL)

## [0.32.0] - 2026-12-23

### Added
- Audit log: every API request, reading or changing, is logged with user, helper link or API token, address and IDs; results, awards, registrations and member roles with the old and new values (by @HB9HIL)

### Fixed
- Admin panel: creating a user with an email address that another account uses no longer leaves a user without email behind (by @HB9HIL)

### Security
- Setting a password in the admin panel ends all sessions of the user and revokes the API tokens (by @HB9HIL)

### Chore
- Go tests run in parallel on an in-memory PostgreSQL: `internal/web` in about 6 instead of 70 seconds (by @HB9HIL)
- Tests for the admin panel: access, user and club deletion, passwords, second factor, sessions, maintenance mode (by @HB9HIL)
- Tests for the hourly cleanup and the requeueing of print jobs (by @HB9HIL)

## [0.31.1] - 2026-12-22

### Security
- Search engines are asked not to index any page except the login (`X-Robots-Tag: noindex`) (by @HB9HIL)

## [0.31.0] - 2026-12-22

### Added
- Kiosk display: on phones a search by name or club, and rankings that start collapsed when there are more than two; `?collapse=` and `?search=` (also chosen on *Create kiosk link*) turn either on or off for every screen size (by @HB9HIL)
- Kiosk links can be copied again and come with a QR code to download for a notice at the range; links created before stay hidden (by @HB9HIL)

### Fixed
- Kiosk display on phones: compact header, lanes in rows of up to six and rankings that scroll instead of being cut off (by @HB9HIL)

## [0.30.2] - 2026-12-22

### Changed
- Reservations list: online bookings show the club they are assigned to in the master data instead of the name the club typed; calmer rows with a status badge only for active and finished reservations (by @HB9HIL)

### Added
- `/.well-known/security.txt` pointing to the private vulnerability reporting channel (by @HB9HIL)

### Fixed
- Online booking: a licence typed with spaces or other characters (`123 456`) is stored as its digits (by @HB9HIL)

### Security
- Adding a user who is already a member no longer changes their role, which let a club manager demote an admin (by @HB9HIL)
- The second factor cannot be replaced while it is on (by @HB9HIL)
- Password checks of a logged-in session (email, password, second factor, account deletion) stop after five wrong passwords in 15 minutes (by @HB9HIL)
- A password reset also revokes the account's API tokens (by @HB9HIL)

### Chore
- End-to-end test for cross-tenant isolation: a club member cannot read or write another club's data by object ID (by @HB9HIL)

## [0.30.1] - 2026-12-22

### Changed
- Online booking: each announced shooter needs a birthday or a licence, no longer always the birthday (by @HB9HIL)

## [0.30.0] - 2026-12-20

### Added
- Prize money per rank for special prizes (per programme) and the club competition (per event), shown with a total in the reports and on the club competition (by @HB9HIL)

### Changed
- The lane tiles on kiosk displays stretch over the full width of the screen (by @HB9HIL)
- Kiosk displays fit one screen: the rankings use the text size of the lane tiles and fill the height down to the bottom edge, showing as many lines as fit (by @HB9HIL)
- Kiosk displays and open event pages reload when the event's settings are saved, e.g. *Show lane status on the rankings* (by @HB9HIL)

### Fixed
- Kiosk displays and open event pages show a lane taken out of or back into service at once, also for events more than a week away (by @HB9HIL)
- Special prizes count a club's participants over all programmes with special prizes, each shooter once, instead of per programme, as the Lupi championship rule means it (by @HB9HIL)
- Copying an event or saving it as a template no longer lists modules twice; migration 0046 cleans up open events and templates (by @HB9HIL)

### Chore
- Dependency updated (by @dependabot)

## [0.29.3] - 2026-12-13

### Fixed
- German: *Scheibe*, *Anmeldungen* and *Auszeichnungen* are capitalized in the results and the statistics (by @HB9HIL)

## [0.29.2] - 2026-12-13

### Changed
- The button *Awards handed out* in the results is orange, like the open awards on the dashboard (by @HB9HIL)

## [0.29.1] - 2026-12-13

### Fixed
- Lane sheets, result sheets, wreath cards, control strips, print forms and certificates show the day the shooter registered instead of the event's main day or days (by @HB9HIL)

## [0.29.0] - 2026-12-13

### Added
- Module *Multiplier*: a programme can give every shooter a whole-number factor in a range, e.g. a card drawn for a lucky target; the total is the points times the factor in rankings, awards, classifications, reports and print forms, entered on the result card and in the result import (by @HB9HIL)
- Rankings can be filtered by name or club, so a shooter's rank is found at once; the dashboard search opens the results of a shooter who has finished (by @HB9HIL)

### Changed
- Report PDFs name standblatt.ch in the footer instead of Standblatt (by @HB9HIL)

### Fixed
- Paging e2e test no longer fails when the random club name ends in 5 (by @HB9HIL)
- Templates can no longer be closed; a closed template could not be edited (by @HB9HIL)

## [0.28.7] - 2026-12-12

### Fixed
- Built with Go 1.27.5 to fix security issues (by @HB9HIL)

## [0.28.6] - 2026-12-06

### Chore
- Deps updated (by @dependabot)

## [0.28.5] - 2026-11-30

### Chore
- Update deps (by @dependabot)

### Fixed
- The iPhone home-screen app no longer forgets the login when it is closed: logging in, signing up and accepting an invitation end with a full page load (by @HB9HIL)

## [0.28.4] - 2026-11-25

### Chore
- Deps updated (by @HB9HIL)

## [0.28.3] - 2026-11-22

### Chore
- Deps updated (by @dependabot)

## [0.28.2] - 2026-11-19

### Fixed
- Live updates work again when `DATABASE_URL` carries pool parameters such as `pool_max_conns`; the listener connection sent them to PostgreSQL, which refused it (by @HB9HIL)

## [0.28.1] - 2026-11-17

### Changed
- SvelteKit 3.1.1 and adapter-static 4 and some more dependency updates (by @HB9HIL and @dependabot)

## [0.28.0] - 2026-11-14

### Added
- Online booking: admins correct the announced shooters of a request in its side sheet (by @HB9HIL)

### Changed
- Reservations: one list per day for reservations and open booking requests, with a strip of the lanes each one takes; request details open in a side sheet, declined and cancelled requests are folded away, and a confirmed request no longer shows twice (by @HB9HIL)

### Fixed
- Online booking: saving a request through the manage link without changing anything no longer mails the admins or marks the request as changed (by @HB9HIL)
- Updated `@sveltejs/adapter-static` to 3.0.11 (GHSA-jf9x-2fg2-hx4w; only affects Vercel deployments, so not this app) (by @HB9HIL)

## [0.27.1] - 2026-11-11

### Fixed
- Built with Go 1.27.4, which fixes a crash of the HTTP/1 server caused by a race in `MaxBytesReader` (GO-2026-6859) (by @HB9HIL)

## [0.27.0] - 2026-11-11

### Added
- Online booking: clubs pick their lanes per slot from numbered, coloured buttons; lanes other clubs asked for show in yellow (by @HB9HIL)

### Changed
- Confirmed lane bookings show as reserved one slot before they start (by @HB9HIL)
- The number of open booking requests in the sidebar is a red counter (by @HB9HIL)

## [0.26.2] - 2026-11-09

### Changed
- CI runs always finish; a newer push no longer cancels the running one, and only the newest commit moves `:bleeding_edge` (by @HB9HIL)

### Chore
- Deps updated (by @dependabot)

## [0.26.1] - 2026-11-06

### Added
- Registering a shooter for a club they are not in yet; the club is added to the shooter (by @HB9HIL)

### Changed
- `.env.example` sets `STANDBLATT_ENVIRONMENT=development`, so local runs show the environment banner (by @HB9HIL)

### Fixed
- `make dev` no longer ends with "Error 130" when stopped with Ctrl-C (by @HB9HIL)

## [0.26.0] - 2026-11-01

### Changed
- Online booking: the booking page explains the process in three steps, chooses lanes with −/+ buttons, folds long events by day and keeps the choice and the send button at the bottom of the screen; the configuration shows whether the booking is open and every slot (by @HB9HIL)
- Online booking: requests show when they were received (and changed) and are listed first come, first served (by @HB9HIL)
- Mails come as HTML with a button for the link and a table of the booked slots, with the plain text as alternative (by @HB9HIL)

### Fixed
- Online booking: saving a request through the club's link failed with "validation failed" once it had shooters (by @HB9HIL)
- Reservations: times are shown and entered in the event's time zone instead of the browser's, so a browser elsewhere no longer shifts them (by @HB9HIL)

## [0.25.0] - 2026-11-01

### Added
- Online booking: an opening day; before it the booking link only says from when requests are accepted (by @HB9HIL)
- Added link button to open the booking link in a new tab (by @HB9HIL)

### Fixed
- Online booking: slots can only be asked for until two hours before they start, and the deadline is at the latest the last shooting day (by @HB9HIL)

## [0.24.2] - 2026-11-01

### Fixed
- The main day of an event can have shooting times like the other shooting days (by @HB9HIL)

## [0.24.1] - 2026-11-01

### Fixed
- Release images show the tag as version: a tag run no longer reuses the image the master run built for the same commit before the tag existed (by @HB9HIL)

## [0.24.0] - 2026-11-01

### Chore
- Dependency updates (by @dependabot)

### Fixed
- A bare `make` lists the targets instead of starting `make dev`, so the Go analysis of CodeQL no longer hangs (by @HB9HIL)

## [0.23.0] - 2026-10-24

### Changed
- Refactored documentation (by @HB9HIL)

### Fixed
- The help shows keys such as F4 and Enter as keys and term lists as lines instead of their raw markup (by @HB9HIL)
- The placeholder examples of print forms use an invented place instead of a real one (by @HB9HIL)
- The German *Copy* button is capitalised (by @HB9HIL)

## [0.22.3] - 2026-10-24

### Chore
- Deps updates (by @dependabot)

### Fixed
- On iPhones, date and time fields keep the width and height of the fields next to them instead of reaching into them, e.g. *When* and *Where* when saving a training session (by @HB9HIL)
- The server refuses changing requests a browser sends from another origin, so a page on another subdomain can no longer submit a file upload (shooter or result import, images) with the session of a logged-in user (by @HB9HIL)
- The server no longer starts with `STANDBLATT_SMTP_HOST` but without `STANDBLATT_PUBLIC_URL`, so links in mails (password reset, invitations) never take the host from a forged request (by @HB9HIL)
- Built with Go 1.27.3, which distrusts compromised intermediate certificates in `crypto/x509` (GO-2026-6809) when sending mails over TLS (by @HB9HIL)

## [0.22.2] - 2026-10-19

### Added
- Help: *Printing* describes the Standblatt Print Agent app for Windows, macOS and Linux (download, install, connect, the window, updates, removing it) with screenshots of the app (by @HB9HIL)

### Fixed
- The German, French and Italian help keeps the new button name *Set up the printers* and the code field when the help translations are regenerated (by @HB9HIL)

## [0.22.1] - 2026-10-19

### Added
- *Ranges → Set up the printers* has *Connect by code*: type the code the Standblatt app shows to connect that computer to the range, without the link from the app (by @HB9HIL)

## [0.22.0] - 2026-10-19

### Removed
- The print agent (`cmd/print-agent`) and its binaries in the releases: it lives in [standblatt/print-agent](https://github.com/standblatt/print-agent) with a desktop app for Windows, macOS and Linux; the documentation points there (by @HB9HIL)

## [0.21.1] - 2026-10-19

### Changed
- The button to a range's printers on *Ranges* is called *Set up the printers* instead of *Printing* (by @HB9HIL)

### Fixed
- *Ranges → Set up the printers* shows a print agent that stops calling in as *not connected* in red, with when it was last seen, after a minute and without reloading the page (by @HB9HIL)

## [0.21.0] - 2026-10-18

### Added
- **Connecting a print agent by code**: the agent asks for a code (`POST /api/agent/pair`), a member who may manage ranges confirms it for a range on the page `/connect`, and the agent fetches its token once (`POST /api/agent/pair/status`); codes are valid for ten minutes and limited per IP (by @HB9HIL)
- Print agents report their version and operating system; *Ranges → Printing* shows them (by @HB9HIL)
- **Test page** in *Ranges → Printing*: each document row sends a small page (90 × 29 mm) with club, range, printer, options and time to its printer with the options of that row (by @HB9HIL)

### Changed
- *Ranges → Printing* offers every option a print agent reports for a printer, with plain names for the options of the Windows agent; the free-text `lp` options remain for printers of other agents, and a saved setting keeps only the options of its printer (by @HB9HIL)
- The print agent's hello requires `version` and `os` and answers with the club, the range and the routed printers the agent does not report (by @HB9HIL)

## [0.20.1] - 2026-10-18

### Changed
- An API token that lacks a scope its owner's role has is refused with "Not allowed for this API token" instead of naming the role (by @HB9HIL)
- API tokens may call `/api/version` and `/api/auth/options`, and with the permission *Configure events* the module list and the programme library (by @HB9HIL)
- Every API operation is tested with a session and with an API token; the tests fail when an operation has no test that calls it (by @HB9HIL)

## [0.20.0] - 2026-10-18

### Added
- **Roles per club**: the *Users* page has a permission matrix where a club makes its own roles and decides what each may do (see events, run events, configure events, statistics, master data, ranges, print forms, users); admins may always do everything (by @HB9HIL)

### Changed
- Club roles are made of permissions: admin and staff became the roles *Admin* and *Helper* (unchanged rights), new default roles are *Board* and *Member* (sees only the events and rankings); the app shows pages and buttons by permission (by @HB9HIL)
- **Invitations** wait for an answer: the invited person accepts through the link in the mail, with a new account and password or, after logging in, with the account they have; the *Users* page lists open and expired invitations to send again or withdraw. Inviting no longer creates accounts (by @HB9HIL)
- Every API operation of a club declares its permissions, checked before the request is read; tests call every operation with and without them and keep the table of who may call what under review (by @HB9HIL)
- Members who manage the club without the admin role stay within their own permissions: only admins make, change or remove admins, and nobody gives a role more than their own (by @HB9HIL)
- The *Users* page shows members without the admin role only the roles, members, invitations and permissions they may give or change (by @HB9HIL)
- **API tokens** moved from *My training* to the account and reach the whole API: a token gets permissions of the owner's role (and the training scopes) and the clubs it may use, never more than the role allows; presets for a website, a training app and read-only use; `GET /api/token` tells a script what its token may do; at most 600 requests per 5 minutes per token (`STANDBLATT_API_RATE_LIMIT`). Existing tokens stop working and need to be created again (by @HB9HIL)
- The version in the sidebar links to the GitHub repository (by @HB9HIL)

### Removed
- The redirect of the old setup page links (`setup?tab=`) to the configuration pages (by @HB9HIL)

### Fixed
- Uploads larger than 8 KB (shooter and result imports, images, form scans) failed on pods with a read-only file system; they are now kept in memory (by @HB9HIL)
- `make dev` seeded no test event since events got several ranges (by @HB9HIL)

## [0.19.1] - 2026-10-18

### Added
- `make clean` stops the containers and removes installed packages and build output (by @HB9HIL)
- staticcheck runs in `make prepare` and CI (pinned as a Go tool in `go.mod`) (by @HB9HIL)

### Changed
- Go tests copy a migrated template database and hash passwords cheaply, so they run in about 15 instead of 90 seconds (by @HB9HIL)
- Print forms load the scan of the empty form only for the preview, not for every printout (by @HB9HIL)
- The getting-started checklist no longer asks for a range once the club has an event, since events without lanes need none; the help group *Setup* is called *Configuration* like the app (by @HB9HIL)

### Fixed
- A control strip or result sheet that failed to render was answered as an empty PDF instead of an error (by @HB9HIL)
- Print forms of an entry on an event with several ranges printed on the first range instead of the shooter's (by @HB9HIL)
- Certificates of a classification left the club's SSV number empty (by @HB9HIL)
- The getting-started checklist and the shooter searches of the dashboard and the result entry shared cache entries with the shooters page; a programme page now follows live changes (by @HB9HIL)

## [0.19.0] - 2026-10-18

### Added
- **Attempts**: a programme can be shot several times per event, a fixed number or unlimited (further attempts at a shooting festival, an annual programme); the best, first or last attempt counts in rankings, club competition, special prizes and My training, further attempts can have their own price, awards go to every attempt or only the counting one, and the registration takes several attempts at once (by @HB9HIL)
- **Classifications**: rankings over several programmes or attempts of an event, e.g. a section championship as a sum of programmes or a club championship over the best three attempts; only the best programmes can count, incomplete shooters can be left unranked, the tie-break order is configurable (series, single shots, mouches, age) and classes rank age categories separately; shown on Rankings, kiosk displays and as a PDF/CSV report, copied for next year (by @HB9HIL)
- **Event templates**: a club saves an event as a template (modules, settings, ranges, programmes, classifications) and starts new events from it; templates take no registrations and are edited like events (by @HB9HIL)
- **Registration documents and certificates**: print forms that print a registration (e.g. a participant card) get a button in the registration; forms that print a rank make certificates from every ranking and classification, for a range of ranks and one class, as one PDF or on their own printer (by @HB9HIL)
- **Wreath card and control strip as print forms**: both print with built-in print forms that a club can copy and change (fields, logo); an event chooses its forms in the modules *Awards* and *Control strip*. Print forms have a data source (results of a programme, a registration, a rank) that decides their fields, and text can be italic or wrap (by @HB9HIL)
- **Images in print forms**: each club has an image library (PNG or JPEG) for logos and letterheads; the form editor places images like any other element, and exported forms carry their images (by @HB9HIL)

### Changed
- **Configuration**: an event's set-up has its own area, separate from the pages used on the day: *General*, *Modules*, *Programmes*, the pages of switched-on modules (reservations with the online booking, classifications, kiosk displays, helper links) and *Copy & close*, with their own sidebar; the operation sidebar shows only what the event uses. The **Modules** page switches building blocks on and off, says why one is locked and holds their small settings (award value on wreath cards, club excluded from the club competition). Staff no longer see the configuration; old setup links lead to the new pages (by @HB9HIL)
- **Club modules**: clubs switch their own building blocks on and off under *Club modules*, starting with print forms; the choice of a programme's print form is the module's section on the programme page (by @HB9HIL)
- **Programme page**: a programme opens as a page instead of a side sheet, with sections for the programme, series, prices and the switched-on modules (attempts, awards, club competition, kiosk); the section *Use* (active, range, combination, print form) and the special prizes save at once, also while shooters are registered. The programme list only shows the programmes with their status (by @HB9HIL)
- A new event starts from a kind (shooting festival, annual programme or training, Feldschiessen, club championship or a custom selection) that switches on the matching modules (by @HB9HIL)
- **Modules**: every event switches its building blocks on and off (lane assignment, so an event can use a range and its print agent without lanes, reservations with the online booking, lane sheet, control strip, ammunition desk, attempts, awards, special prizes, club competition, classifications, kiosk displays, helper links); the API refuses the operations, documents and reports of a module that is off, and a module that holds data (e.g. kiosk links) cannot be switched off. Existing events keep everything they had (by @HB9HIL)
- API: `EventSettings` lost `noLaneSheet`, `noControlStrip` and `ammoIssue`; events have `modules` and `modulesInUse` instead, `create-event` without `modules` switches on all but the ammunition desk and `GET /api/modules` lists them (by @HB9HIL)

### Fixed
- The README is short again and points to the help and the docs; the unused setting `STANDBLATT_PRICE_LABEL` is gone from the docs and `.env.example` (by @HB9HIL)
- The dashboard of an event without lane assignment or range showed registrations as waiting with *Assign lane*; they are listed as *Registered* with the time they were made and *Results*, *Edit* and *Finish* (by @HB9HIL)
- Copying an event that was itself a copy failed when the first copy had no booking days (by @HB9HIL)
- The German, French and Italian help of *Enter results* showed a paragraph of the CSV import instead of how results are saved (by @HB9HIL)

## [0.18.0] - 2026-10-18

### Added
- Events without a range, e.g. an annual programme whose results are entered afterwards: no lanes, reservations or online booking (by @HB9HIL)
- Lane sheet and control strip can be switched off per event (by @HB9HIL)
- Series can record single shots: the series is their sum, and the total alone can still be entered (by @HB9HIL)
- **Enter results**: results from paper or the scoring system shooter by shooter, without the desk; registrations are created as needed (by @HB9HIL)
- Results can be imported from a CSV file, e.g. exported from the scoring system; unknown shooters are created (by @HB9HIL)
- **Print forms**: results, down to single shots, printed onto pre-printed sheets such as the army's lane sheets; an editor modelled on Wavelog's QSL card designer (fields palette, rows of shot boxes, snapping with guides, multiple selection, align and distribute, undo, rulers and zoom, autosave every minute that can be switched off) over a scan of the empty form, with repeats, a printer offset and an exact PDF preview, export and import; a programme chooses its form and scorer links can print it at the lane (by @HB9HIL)

### Fixed
- The event line in the sidebar no longer ends in a dangling separator (by @HB9HIL)

## [0.17.3] - 2026-10-17

### Added
- One print agent can serve several ranges: `STANDBLATT_AGENT_TOKEN` takes several tokens separated by commas (by @HB9HIL)
- Duplicate clubs can be merged on the Clubs page, including their registrations in closed events (by @HB9HIL)

### Changed
- Lane groups are gone: each distance is a range of its own with lanes from 1, e.g. *Pistol 25 m* and *Pistol 50 m*, so online booking, reservations and scorer links work per distance. Existing groups become ranges on upgrade, with registrations, reservations, scorer links, programmes and print settings moved along; add a print agent token for each new range, and check kiosk links limited to a range and scorer links whose lanes spanned both distances (by @HB9HIL)
- Club names are matched against the club list regardless of upper case and spaces; a new shooter's club, a CSV import and a confirmed lane booking suggest similar clubs and only create a club after an explicit choice (by @HB9HIL)

## [0.17.2] - 2026-10-17

### Added
- Club pages and helper links show a bar while there is no connection (by @HB9HIL)

### Changed
- Rankings offer PDF and CSV instead of Print; rankings are no longer sent to the range's printer (by @HB9HIL)
- The sidebar groups Shooters and Clubs under Master data (by @HB9HIL)
- On phones and tablets PDFs go to the share sheet instead of a new tab (by @HB9HIL)
- On phones tables show their main columns with the rest below the name, and the setup tabs become a list, so no page scrolls sideways (by @HB9HIL)

### Fixed
- PDF links on helper pages work (they were sent without the helper code) (by @HB9HIL)
- On phones the sidebar closes after choosing a page (by @HB9HIL)
- Installed on an iPhone, the app keeps its headers below the status bar and nothing scrolls behind it (by @HB9HIL)
- Training sessions saved offline are no longer lost when the login expired or the upload is refused, stay with the account that typed them, and the app opens offline (by @HB9HIL)
- A failed save without a connection says so instead of "Failed to fetch" (by @HB9HIL)

## [0.17.1] - 2026-10-17

### Added
- CodeQL code scanning and a `govulncheck` job in CI (by @HB9HIL)

### Fixed
- Built with Go 1.27.2, which fixes an HTTP/2 crash in `net/http` (GO-2026-6617) (by @HB9HIL)
- The admin logout cookie is `Secure` and `SameSite=Strict` like the login cookie (by @HB9HIL)

## [0.17.0] - 2026-10-17

First public release.

### Added
- Events with programmes, age categories (SSV rules), online booking and lane reservations (by @HB9HIL)
- Registration desk with lanes, result entry, awards and the award handout (by @HB9HIL)
- Rankings, club competition, special prizes, kiosk displays and live updates (by @HB9HIL)
- Documents (lane sheet, control strip, result sheet, wreath card, rankings) and printing through a print agent at the range (by @HB9HIL)
- Helper links for scorers, ammunition and results desks; personal training log with API tokens (by @HB9HIL)
- User interface, documents and help in English, German, French and Italian (by @HB9HIL)
