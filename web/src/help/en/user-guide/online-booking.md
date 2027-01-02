# Online booking

With **online booking**, external clubs ask for lanes themselves. The organizer puts a link into the invitation; a club picks the lanes it wants in each time slot and announces its shooters. An admin confirms or declines every request.

## Switching it on {#setup}

The online booking is part of the module *Reservations* (it needs a range and *Lane assignment*): on **Reservations** in the configuration, **Switch on** is all it takes. The page then shows the link with a QR code for the invitation, whether clubs can ask right now (*Opens on*, *Open until* or *Deadline passed*) and the slots it offers, each day with the start of every slot and its breaks.

![Online booking in the configuration](../images/screenshots/booking-setup.png){ .screenshot }

Without changes, every day of the event is open during its shooting times (see [Events](events.md#settings)), or from 08:00 to 17:00 when it has none, in slots of 30 minutes, and requests are accepted right away until 14 days before the first day. A slot can be asked for until two hours before it starts. **Adjust** changes this:

- **Shooting from** and **Shooting until**: the hours of every day without shooting times.
- **Break from** and **Break until**: an optional break, e.g. for lunch.
- **Slot length (minutes)**: how long one slot is.
- **Lanes per slot and club**: a limit per request; empty means no limit.
- **Booking opens**: the first day clubs can ask; until then the link only says from when.
- **Deadline**: the last day clubs can ask or change their request, at the latest the last shooting day.
- **Days with other hours**: one line per day of the event, e.g. Friday 17:00–20:00. The days come from the event and follow it when you add or remove one.

**New link** replaces the link; the old one stops working. **Switch off** closes the booking; requests and confirmed reservations stay. *Copy for next year* takes the hours along, but not the link, the opening day and the deadline.

## What a club sees {#club}

The link opens a page without login. It explains the process in three steps and shows every slot that starts in more than two hours with the lanes of each range as numbered buttons: green is free, yellow is free but asked for by another club whose request is not confirmed yet, faded red is taken, and the club's own choice is dark with a green frame. Before the opening day it only says from when the booking is open. Only confirmed reservations make a lane taken; names of other clubs are never shown. With more than two days, each day is folded and shows how many slots the club chose on it.

![The booking page of a club](../images/screenshots/booking-public.png){ .screenshot }

The club taps the lanes it wants in each slot (a second tap takes one out again; with a limit per slot the other buttons lock once it is reached) and enters its name, a contact person, email and phone, and its **Shooters**: last name, first name, birthday and optionally the licence. **Paste list** takes rows copied from Excel (last name, first name, birthday, licence). The shooter list can follow later; programmes are chosen at the range as usual.

A bar at the bottom of the screen counts the chosen slots and lanes and holds **Send request**. Afterwards the club gets a mail with a personal link. Through it, it can check the status, change the request or cancel it until the deadline. Changing the slots of a confirmed request releases its lanes and the request waits for a new confirmation; adding shooters keeps it confirmed.

## Confirming requests {#confirm}

Every admin with an email gets a mail for each new, changed or cancelled request. On **Reservations**, an open request is marked *requested* among the reservations of its day, with the lanes the club wants (slots in a row on the same lanes are one line); the sidebar shows how many requests are waiting as a red counter. A click on the club's name opens the request with its contact, slots and shooters. It shows when the request was received, to the second, and an open one also when the club last changed it, so when two clubs want the same lanes, the first one can get them. Declined and cancelled requests are folded away below the list.

![Booking requests on the reservations page](../images/screenshots/booking-requests.png){ .screenshot }

- **Confirm** gives each slot the lanes the club picked, as an ordinary reservation named after the club that shows as reserved one slot before it starts, and mails the lane numbers to the club. A picked lane that is taken by then is replaced by another free lane of the range, neighbours where possible. When a slot has too few free lanes, nothing is reserved and the message names the slot; move a reservation or decline.
- **Confirm** first asks which **Club** of the master data the request belongs to, because the club typed its name itself: the club with the same name is chosen already, clubs with a similar name are suggested, and *New club* creates it. The request then shows the club it was matched to.
- **Confirm** also takes the shooters into the master data, in that club: a shooter is found by licence, else by name and birthday, and created otherwise. Existing shooters are never overwritten, because the list comes from a public form; only a missing birthday or licence is filled in. Shooters added after the confirmation are taken over with **Take over shooters**.
- **Confirm** and **Decline** are on the line of an open request and in the request itself; **Take over shooters** only in the request.
- **Edit** next to the announced shooters corrects the list of an open or confirmed request, for example a typo or a missing licence. Shooters taken over already keep their link to the master data; a changed one counts as new and is taken over again with **Take over shooters**.
- **Decline** asks for an optional reason, which goes to the club by mail. Lanes the request held are free again.

The reserved lanes are ordinary [reservations](reservations.md) marked *online booking*: change their lane numbers there if needed, and open the request again through their name or **Request details** in their menu. At the event, the shooters are found with the normal search at the registration desk, and their lanes are [released](reservations.md#release) once they are finished. The report *Lane bookings* under [Statistics and reports](statistics-reports.md) lists every club with its slots, lanes and shooters.
