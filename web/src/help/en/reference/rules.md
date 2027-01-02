# Competition rules

This page describes the rules exactly as Standblatt implements them.

## Age category {#age-categories}

The category follows from *event year − birth year*. Without a birthday a shooter counts as Elite. The category is fixed when the shooter registers.

| Category | Short | Age in the event year |
|---|---|---|
| U10 | U10 | up to 9 |
| U13 | U13 | 10–12 |
| U15 | U15 | 13–14 |
| U17 | U17 | 15–16 |
| U19 | U19 | 17–18 |
| U21 | U21 | 19–20 |
| Elite | E | 21–45 |
| Senior | S | 46–59 |
| Veteran | V | 60–69 |
| Senior veteran | SV | 70 and older |

The event year is the year of the event's last shooting day, also for shooting days in the year before.

## Registration

A registration is refused when:

- a programme does not belong to the event, is chosen twice or is not active, or more attempts are chosen than it allows;
- a programme has no price for the shooter's age category ("not open to the age category");
- two variants of the same programme are chosen;
- a programme takes series from another programme that is not chosen, or the number of picked series does not match;
- the lane is taken by another active registration or is out of service;
- the shooter is already registered for one of the programmes at this event (a shooter shoots each programme once per event unless it allows several [attempts](../user-guide/programmes.md#attempts); another variant in a separate registration is fine).

A reserved lane can still be used after a confirmation.

## Results

Every series must be entered. Points lie between 0 and the series maximum (by default shots × 10), mouches between 0 and the number of shots, and only on series that track mouches. Saving results gives the most valuable award the total reaches; saving them again does the same, except that an award somebody chose or that was already handed out stays as long as the new total still reaches it. Once every programme of a registration has results, the registration is completed and its lane becomes free.

### Combinations

A programme marked *combinable with* another programme can take series from it: at registration the shooter picks which series (for example series 2 and 3 of a four-series programme for a two-series programme). The picked series are copied in ascending order and renumbered from 1; the combined programme cannot be edited on its own and follows every change of the source.

## Awards

An award tier is available to an age category only if it has a limit for it. A shooter can choose any tier whose limit the total reaches; the most valuable tier is listed first and given by default when the results are saved. The server checks the choice.

## Ranking {#ranking}

All results of a programme are ordered by:

1. higher total;
2. the series compared from the last one backwards (the better last series wins, then the second-to-last, …);
3. more mouches;
4. age: among juniors (U10–U21) the younger shooter first, among the others the older shooter first; non-juniors rank before juniors.

Ranks are consecutive (1, 2, 3, … even on equal results). The same ranking feeds the staff pages, kiosk screens, the ranking PDF and CSV, and special prizes.

## Club competition {#club-competition}

Only programmes marked *counts for the club competition* take part, and only completed results of shooters with a club.

- The score of a result is the sum of its first two series.
- A club with fewer than 5 participants is listed as *not ranked*.
- Of *n* participants the best *max(5, ⌊n/2⌋)* are mandatory, the rest are optional.
- Result = ⌊(Σ mandatory + 0.02 × Σ optional) / number of mandatory × 1000⌋ / 1000, i.e. truncated to three decimals.
- Ties: more participants first, then the sorted scores compared one by one.
- The club excluded in the settings of the module *Club competition* (usually the host) keeps its place in the list but gets no rank ("out of competition").
- **Prize money per rank** in the same settings (e.g. 40 / 30 / 20) pays the ranked clubs from rank 1 on; ranks beyond the list and the excluded club get none. The club competition on **Statistics** and the report show the amounts and their total.

## Special prizes {#special-prizes}

A programme can award special prizes to the best ranks of every age category. Three numbers define them, a fourth setting pays them:

- **Ranks per category**, e.g. 3;
- **minimum participants per category** in this programme, e.g. 10;
- **minimum participants of the shooter's club** in all programmes of the event with special prizes, each shooter counted once, e.g. 4: a club with two shooters in one of these programmes and two others in another has four;
- **prize money per rank**, optional, e.g. 20 / 10 / 5 for the first three winners of every category; the report shows the amounts and their total.

Per age category with enough participants, the first shooters in ranking order whose club has enough participants win; shooters whose club has too few are skipped and the next one moves up. Shooters without a club are not eligible unless the club minimum is 0. The report lists both the winners and the skipped shooters with the reason.

!!! example "From the brochure to the settings"
    A brochure says: *"In every category, ranks 1–3 receive a special prize, provided the category has at least 10 participants and the shooter's club at least 4."* That is ranks 3, category minimum 10, club minimum 4.

## Lane lists

Lanes are written as a list of numbers and ranges: `1, 5, 7-10`. Standblatt prints them compactly, turning runs of three or more into ranges (`1-3, 5, 7, 8`).

## Money and numbers

Amounts are shown as `CHF 1'234.50`, dates as `dd.mm.yyyy`. On wreath cards the value can be printed in words in the event's language, e.g. *Fünfundzwanzig Franken*, *Septante et un francs*, *Ventitré franchi*.
