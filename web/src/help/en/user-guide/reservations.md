# Reservations

**Reservations** blocks lanes of the event's range for a time, for example for a training or a group. It is the page of the module *Reservations*, which needs a range and *Lane assignment*.

![Reservations](../images/screenshots/reservations.png){ .screenshot }

**New reservation** asks for:

- **Description** and, on several ranges, the **Range**.
- **Lanes**: a list like `5` or `1, 5, 7-10`.
- **From** and **To**: the time span. Reservations on the same lane may not overlap; back-to-back is fine.
- **Show as reserved (minutes before)**: lead time from which the lanes show as reserved on the dashboard and kiosk.

The list shows one block per day in the order of time. It marks a reservation *active* from its lead time on and *finished* afterwards, and a strip of small boxes shows which lanes of the range it takes (from tablet width on); **show past** adds the finished ones. Its menu offers **Release lanes**, **Edit**, **Copy** and **Delete**.

Reservations belong to the range. An event shows those between its first and its last shooting day, also when they were made in another event on the same range, and takes new ones only for this time. In a closed event the page shows all of them and nothing can be changed.

Reserved lanes can still be assigned to a shooter after a confirmation. The server announces the start and end of reservations by itself, so screens change without reloading.

## Releasing lanes early {#release}

Lanes that are no longer needed before the end become free at once, for shooters and for new reservations. The reservation stays in the list with the time, *released at 10:41*.

- **Booked online with announced shooters**: when all of them are finished, because all results are entered or through *Finish shooting*, every lane is released.
- **Booked online without announced shooters**: when a shooter registered for the club of the booking finishes on a reserved lane, this lane is released; the others stay reserved.
- **Everything else**, for example after a no-show or for reservations made by hand: **Release lanes** in the menu.

Slots of the same booking after a break stay reserved. To take lanes back, **Copy** the reservation, or **Edit** it when only some of its lanes were released.

## Online bookings {#online}

Open requests that external clubs send through [online booking](online-booking.md) appear in the same list, marked *requested*, with the wanted lanes in amber. Once confirmed, they become ordinary reservations named after the club they were assigned to and marked with a globe; declined and cancelled requests are folded away below the list.

Slots of one booking that follow each other on the same lanes are one line with the whole time. *2 slots* on the line unfolds them, to edit or delete a single slot; **Delete** on the line itself removes all of them.
