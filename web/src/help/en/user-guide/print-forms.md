# Print forms

A print form puts results onto a pre-printed sheet, e.g. the lane sheets the army supplies for the obligatory programme: the shots are entered at the lane or afterwards, and the sheet is printed instead of filled in by hand. Filling in sheets by hand stays possible; print forms are optional and can be switched off under **Club modules** (see [Club modules](events.md#club-modules)).

Why and how print forms work: [Print forms on pre-printed sheets](../explanation/printing.md#forms).

## Create a form {#create}

**Print forms** (permission *Print forms*, in the club part of the sidebar) lists the forms of the club. **New print form** asks for a name, what the form **Prints** (see [Data source](#source)) and a paper size, then opens the editor. It has three columns:

- **Fields** on the left: everything a form can print, in groups, with an example each and a search. A click adds the field below the lowest element; dragging it onto the sheet puts it where you drop it.
  - *Own text* prints fixed text, *QR code* and *Barcode* print their value as a code, *Line* draws a line.
  - *Shooter*, *Club and event* and *Result* print one value each, e.g. the name, the total or the points of a series.
  - *Single shots* adds a whole row of shot boxes: *Shots of series 1* is one element `{{s1.shot#}}` repeated once per shot, 8 mm apart.
- The **Sheet** in the middle shows the form true to scale over the scan, with made-up values; **Show field names** shows the placeholders instead. Rulers in millimetres run along the top and the left, the zoom goes from 50 to 200 %.
- **Properties** on the right edit the selected element exactly: its **Value** (placeholders such as `{{shooter.name}}` are filled in when printing), **x** and **y** in millimetres from the top left corner, **Width** and **Height** (a width of 0 lets text run to the right edge), **Font size**, **Bold**, **Italic**, **Wrap text** (the text breaks into lines within the width, each as high as the height) and **Alignment**. **Repeat** prints it several times, moved by **dx** and **dy** each time; `#` in a placeholder counts 1, 2, 3, …. Below, the **Form** sets the name, the size of the sheet, the printer offset and the **Scan of the empty form**: a PNG or JPEG of the whole sheet that appears behind the sheet so the fields can be placed onto the boxes of the form; it is never printed.

**Save** stores the form; a dot on the button shows unsaved changes, and leaving the page with them asks first. With **Save automatically** (on unless you switch it off; the browser remembers it) unsaved changes are stored every minute. **PDF preview** opens the saved form exactly as the PDF renders it, which can differ slightly from the sheet in the browser.

## Data source {#source}

What a form **Prints** decides its fields and where it is printed:

| Prints | Fields | Printed from |
|---|---|---|
| Results of a programme | shooter, club, event, series, single shots, total, award and its value | the results of a programme (see [Use a form](#use)) or as the event's wreath card |
| A registration | shooter, club, event, range and lane, every programme with its shots, barcode and results, passes, QR codes of the registration and to the ranking | as the event's lane sheet, control strip or result sheet; with a button in the registration |
| A rank | shooter, club, event, rank, total, ranking, class | certificates from the rankings |

The source can be changed in the editor under **Form**; fields the new source does not know print nothing.

Every placeholder: [Form placeholders](../reference/form-placeholders.md).

## Built-in forms {#builtin}

Standblatt prints the lane sheet, the control strip, the result sheet and the wreath card with **built-in forms**, listed below the forms of the club. **Copy** turns one into a form of the club that can be changed like any other, e.g. to move the fields onto another pre-printed wreath card or to add the club's logo. An event then chooses it (see below).

A copy takes its fixed texts, such as the titles, in your language; the built-in forms print them in the language of the event.

## Choose the forms of an event {#event}

**Configuration** → **Print forms** of an event lists its documents: the result sheet always, *Lane sheet*, *Control strip* and *Wreath card* while their module is on (the wreath card belongs to *Awards*). Each prints with the **Built-in** form or with a form of the club that prints the same data; the choice is saved at once. When the chosen form is deleted, the built-in form prints again. The form of a programme is chosen on its page (see [Use a form](#use)).

## Lists of programmes {#lists}

A registration can have any number of programmes. Two elements of forms that print **A registration** list all of them: **Programmes with barcodes** as on the lane sheet, with a box to tick, the shots and the barcode, and **Results of all programmes** as on the result sheet, with the series, the total and the award; programmes without results are left out there. The list fills the width and height of its element. Programmes that do not fit print on another page, which repeats everything else on the form.

![Print forms with the built-in forms and the image library](../images/screenshots/print-forms.png){ .screenshot }

## Registration documents and certificates {#certificates}

A form that prints **A registration** besides the event's own lane sheet, control strip and result sheet, e.g. a participant card or a receipt, appears in the registration with a button of its own name; it prints on the printer of *Print forms (pre-printed)*.

A form that prints **A rank** makes certificates through **Certificates** on **Rankings**, printed on the printer of *Certificates* of the event's first range; see [Print certificates for the best ranks](../how-to/certificates.md).

![Certificates from a ranking](../images/screenshots/certificates.png){ .screenshot }

## Arrange the elements {#arrange}

- **Move** an element by dragging it, **resize** it by its corner. The pink dot on the last box of a repeated element drags the spacing.
- While moving, the element **snaps** to the edges and centres of the other elements and of the sheet, and a pink guide shows the line; elsewhere it snaps to whole millimetres. Hold Alt to place it freely.
- **Select several** with Shift or Ctrl and a click, or draw a frame around them on the empty sheet. Dragging moves them together; font size, bold and alignment then apply to all of them.
- A **right click** opens the menu: *Duplicate*, *Bring to front*, *Align* (edges, centres, distribute evenly), *Centre on the sheet* and *Delete*.

Keys: [Print form editor](../reference/shortcuts.md#print-forms).

## Images {#images}

Logos, letterheads and other pictures come from the club's image library below the list of **Print forms**: **Upload image** adds a PNG or JPEG of at most 2 MB, named after its file. In the editor, the group **Images** of the fields lists them; a click or a drag puts one onto the sheet, 30 mm wide with the image's own proportions. Its properties choose another **Image**, its position and size, and **Keep the aspect ratio** sets the height to match the width again. An image can be repeated like any other element.

An image can be deleted only while no form shows it. **Export** puts the images of a form into its file, and **Import** adds them to the library, reusing an image of the same name the club already has.

## Calibrate the printer {#calibrate}

**Printer offset right (mm)** and **Printer offset down (mm)** under **Form** move every element (negative to move left or up). **Test print** opens the saved form with the offset and without the scan; the preview ignores the offset. Why: [Calibration in principle](../explanation/printing.md#calibration). Steps: [Print results onto the army's lane sheets](../how-to/army-sheet.md#calibrate).

## Use a form {#use}

A programme chooses its form in the section **Print form** of its programme page, also while shooters are registered. Completed results then offer **Print onto form**: in the results at the desk, in *Entered now* on **Enter results** and on helper links of scorers and results clerks (see [Helpers](helpers.md)). It prints on the printer of *Print forms (pre-printed)* of the registration's range, otherwise the PDF opens (see [Printing](printing.md)). Steps: [Print results onto the army's lane sheets](../how-to/army-sheet.md).

**Export** downloads a form as a file, with its images, and **Import** reads it again, e.g. to share a form with another club.
