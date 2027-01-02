# Links without login

These links open a page without logging in. Whoever has the link can use it, so send it only to the people it is meant for.

| Link | Made by | Shows | Valid |
|---|---|---|---|
| Kiosk link `/kiosk/<secret>` | **Create kiosk link** on **Kiosk displays** in the configuration | the live rankings of the event: programmes and classifications with *Show on kiosk displays*, and the lane status with *Show lane status on the rankings* | until **revoke** or the event is deleted |
| Ranking link `/r/<code>` | the QR code on the result sheet, with the module *Ranking by QR code* | the ranks of the sheet's shooter and the rankings of the event (see [Give shooters a link to their rank](../how-to/public-ranking.md)) | while the module is on and the registration exists |
| Helper link `/h/<secret>` | **Create helper link** on **Helper links** in the configuration | a reduced desk of the event for one [helper role](permissions.md#helper-links) | until **revoke**, the event is closed, or seven days after the last shooting day (or its creation, if later) |
| Booking link `/b/<code>` | **Switch on** on **Reservations** in the configuration | the slots of the event with the free lanes per range, and the request form | until **New link** or **Switch off**; requests only from the opening day until the deadline |
| Booking manage link `/b/manage/<secret>` | mailed to the club after **Send request** | the status of the club's request; change or cancel it | changes and cancelling until the deadline |
| Invitation link `/invite/<secret>` | **Invite by email** on **Users** | the club and the role; accept with an account or a new password | seven days; ends when accepted, withdrawn or sent again |
| Connect page `/connect?code=<code>` | opened by the Standblatt Print Agent app | the computer of the code; club, range and name of the agent | the code: ten minutes; needs a login with *Ranges and printers* |
| Email confirmation `/verify?token=…` | adding or changing the email address, sign-up | confirms the address | seven days |
| Password link `/reset-password?token=…` | **Forgot your password?**; the operator in the admin panel | sets a new password | one hour; from the operator seven days |

The secret part of helper, manage and invitation links is shown or mailed once and stored only as a hash: a lost link cannot be shown again, only replaced. Kiosk links only show what hangs in the hall anyway, so they are kept and can be copied again on **Kiosk displays** (links created before version 0.31 cannot).

## URL parameters {#parameters}

| Parameter | Link | Effect |
|---|---|---|
| `?theme=dark`, `?theme=light` | kiosk | dark or light display |
| `?language=de` (`fr`, `it`, `en`) | kiosk, helper | language of the page instead of the event's language |
| `?range=<id>` | kiosk | on an event with several ranges: only that range's lanes, its programmes and the programmes without a range |
| `?collapse=on`, `?collapse=off` | kiosk | rankings start collapsed on every screen, or never; without it they are collapsed on phones and tablets when there are more than two |
| `?search=on`, `?search=off` | kiosk | search field on every screen, or none; without it only on phones and tablets |
| `?scroll=on` | kiosk | the page shows the whole rankings and scrolls on every screen; without it a large screen shows what fits, and every ranking ends after 50 lines |
| `?code=` | connect | the code to confirm, filled in by the app |

**Create kiosk link** writes the theme, the language, the range, the collapsing, the search and the scrolling chosen there into the link.
