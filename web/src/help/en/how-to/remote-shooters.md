# Let clubs take part remotely

You need this when shooters of another club shoot the programme on their own range and send the results in. They are ranked with everybody else, and the badge **R** tells where they shot. Switching it on needs the permission *Configure events* (see [Roles](../user-guide/users.md#roles)).

## Switch it on {#module}

Under **Configuration** → **Modules** of the event, switch on **Remote shooters**.

## Register the shooters {#register}

If you know in advance who takes part, register them at the desk like everybody else (see [Dashboard](../user-guide/dashboard.md)) and tick **Shoots elsewhere (remote)**. The lanes disappear from the dialog: a remote shooter never takes one. The shooter waits under *Remote* on the dashboard, not under *Waiting*, until the results are in.

You can also skip this step: entering a result registers the shooter.

## Enter the results {#results}

- **Registered shooters:** click the shooter under *Remote* on the dashboard and enter the series.
- **A list from the club:** on **Enter results**, tick **Shot elsewhere (remote)** and enter shooter by shooter. The tick stays for the next shooters; remove it before you enter results shot on your range.
- **A file:** add the column `remote` with `yes` to the [result import](../reference/csv-import.md#results).

If a shooter is already registered for the programme without the mark, a remote result is refused. Open the registration, tick **Shoots elsewhere (remote)**, save and enter the result again.

## What the mark does {#mark}

- Rankings, classifications, kiosk displays and the ranking PDF show **R** after the name and explain it above the table (*Remote = shot elsewhere*); the ranking CSV has the column *Remote*.
- With several attempts, the mark is that of the attempt that counts. A classification shows it as soon as one of the counting results was shot remotely.
- Ranks, awards, special prizes and the club competition count remote results like all others.

To correct the mark, open the registration, change the tick and save. The module cannot be switched off while a registration has the mark.
