# Night Shift in Silkpane

**From a mountain lake to the Milky Way** · A field guide to writing, editing and screening a landscape story in a single workspace.

![Turquoise water, evergreen slopes and clouds reflected in Moraine Lake](Images/Moraine.jpg)

*[Moraine Lake](https://commons.wikimedia.org/wiki/File:Moraine_Lake.jpg) · Mike Boehmer*

## 1. Where the eye lands

The first thing I noticed was the little island of trees. Zoom out and it vanishes into the dark shore. Zoom in and the curve of the water leads straight to it. A photograph can carry two stories at once. One reaches a reader across a room. The other rewards the person sitting close enough to pick a trail through the stones.

This issue follows a simple editorial question. **How much of a landscape survives the journey from a photograph to a page, a spreadsheet and a stage?** We start at Moraine Lake, cross to Chile for the change of light and end above a line of telescopes. Two studies of the Colorado River and the Grand Canyon offer a different route through the material. Their locations are part of the captions. The journey is an edit across places and times.

> Keep one still point in view. When the sky changes, the audience will know where to look.
>
> *Night Shift editing brief*

### The working folder

Open `test_file` as a folder in Silkpane. The draft in this tab travels with its photographs and movies. The paper follows the engineering decisions behind the window. A print feature and a slide show tell the story to two different audiences. The workbook holds the measurements they share.

| File | What it holds | A useful first move |
| :--- | :--- | :--- |
| Silkpane.md | The field notebook | Jump to the screening room |
| Night Shift.docx | Illustrated print feature | Select a headline |
| Studio.xlsx | The cut and the measurements | Change a start time |
| Paper.pdf | A technical study | Fit the widest page |
| Showcase.pptx | Presenter edition | Play the sunset |
| Data/Explore.py | An analysis in Python | Find strongest_cut |
| Images | Nine full-size photographs | Compare two horizons |
| Films | Seven moving landscapes | Pause as the light changes |
| Credits.md | A source ledger | Copy a complete credit |

If the folder came from a fresh checkout, use the short setup note in **Credits.md** before you begin. The original footage stays outside the repository. You can read the illustrated print edition or present the slides while the downloads run.

### Choose a reading path

1. **For a first look**, read the opening photograph and jump to the screening room. Play Sunset. Leave the pointer still for a moment.
2. **For an edit**, open the outline, choose *A twenty-four second cut* and keep the workbook nearby. A one-second trim is enough to expose the relationship between the two documents.
3. **For a close reading**, go to the source commentary. Each excerpt links back to the particular revision used for the measurements.
4. **For a screening**, start with the slide deck. Move the film discussion before the technical notes if the audience came for the landscapes.

### A caption in three passes

#### Place

*Moraine Lake, Banff National Park, Alberta, Canada.* A place name grounds the image even for someone who has never seen it. It prevents the next photograph, taken in Chile, from quietly borrowing the wrong geography.

##### Observation

The eye meets a rock ledge before it reaches the water. The reflection in the middle of the lake repeats the bright cloud above it. Calling both surfaces blue would miss the interesting boundary between them.

###### Publication line

**Moraine Lake.** A band of trees narrows to a dark point where the two shores appear to meet. Photograph by **Mike Boehmer**, [CC BY 2.0](https://creativecommons.org/licenses/by/2.0/). The original combines 21 photographs according to the [source record](https://commons.wikimedia.org/wiki/File:Moraine_Lake.jpg).

---

## 2. Finding the horizon

Our second photograph asks a different question. A long lake fits easily between the margins of a page. Its mountains become small at that scale. At full size the same photograph is a useful map of peaks and saddles. The wide view gives the reader direction before the next close view interrupts it.

![A long sweep of Laguna Miscanti between dark peaks in Chile](Images/Miscanti.jpg)

*[Panorama of a beautiful habitat in the desert](https://www.eso.org/public/images/z4a5510-editar-cc/) · A. Duro/ESO*

### The panoramic page

Keep the picture on its own line in Markdown. A caption below the picture can wrap without pulling the picture into a paragraph. Open the photograph from the reading view and use the arrow keys to step through other images in the same folder. Return to the tab to see what changed in your reading of the caption.

There are **4,000 samples across** the panorama. At a displayed width of 760 points the whole view is only about 197 points high. A cinematic shape can make an excellent pause between two dense paragraphs. The same image placed on a tall cover would leave a great deal of space. We reserve that space for the title and the opening question.

### Reading the light

![Pink light on the snow of Licancabur and Jurique under a low cloud ceiling](Images/Volcanoes.jpg)

*[Snowy Licancabur and Jurique](https://www.eso.org/public/images/alma_shiftchange/) · ESO*

Find the brightest patch on the two summits, then follow the slope down to the road. A vehicle at the foot of a mountain does more to communicate distance than an adjective in a caption. We keep it when the picture is reduced for print. A crop on the skyline alone would turn a roadside view into an abstract strip of light.

- **Foreground**
  - Retain the dark ground that supports the road.
  - Check the lower edge at the final display size.
- **Middle distance**
  - Keep both lit summits together.
  - Let the vehicle remain small enough to reward a second look.
- **Sky**
  - Preserve the shelf of cloud above the peaks.
  - Leave space for the change to moving cloud in the next sequence.

### A portable image reference

```markdown
![Snow in the evening light](Images/Volcanoes.jpg)
```

The path begins at this document. A copy of the entire folder can move to a laptop without rewriting it. A copy of the Markdown file alone loses that relationship. For the presenter who receives a single file, the slides carry their own pictures. This distinction matters more on the day of a screening than at the desk where all the originals are available.

## 3. The screening room

### Sunset above a sea of cloud

![A red sunset over cloud seen from Paranal](Films/Sunset.mp4)

*[Sunset at Paranal Observatory](https://www.eso.org/public/videos/pao-sunsetclouds/) · ESO/B. Tafreshi*

The brightest color in the sequence lasts only a few seconds. Play once without touching the controls. Play again and watch the lower left corner. The dark diagonal gives the moving cloud a fixed edge. A static camera can make the wind visible.

For a large preview, open `Films/Sunset.mp4` from the sidebar. Press **Space** to pause or resume. Double-click the picture or press **F** to enter full screen. **Esc** brings back the window. In a separate video tab the left and right arrow keys move by five seconds. A switch to another tab pauses playback.

### La Silla from afternoon to night

![Sunlight passes a tower as the sky changes over La Silla](Films/Cloudscape.mp4)

*[Time-lapse of unique cloudscape over La Silla](https://www.eso.org/public/videos/uhd_cm_lasilla_01/) · ESO/C.Malin*

The tower gives this time-lapse a scale. Its vertical edge stays sharp as the clouds stretch and dissolve. Pause before the bright patch clears the building. Compare the upper left with the open sky on the right. Motion across that boundary makes the passage of time easier to follow than a row of timestamps.

Use the longer film for a demonstration of seeking. Move to roughly the middle of the timeline. Pause before switching to the print feature. Start again from the same point and notice how different the place feels after reading a paragraph about the wind.

### A river without a horizon

![Warm rock colors and blue sky reflected on the Colorado River](Films/Colorado.mp4)

*[River Detail: Colorful Reflections](https://www.nps.gov/media/video/view.htm?id=E914CCBB-155D-451F-67145502215368AD) · NPS Video:Blum, Well, and Wang*

At first the frame contains very little that could be named. The water moves, two colors separate, and the dark strips briefly become a wall. The picture works as a transition because the subject has to be discovered. Place it beside Moraine Lake and compare the smooth and broken reflections.

### A longer look at the North Rim

![Sun, shadow and cloud crossing the Grand Canyon in a series of time lapses](Films/NorthRim.mp4)

*[North Rim Summer Timelapse - B-roll Video](https://www.nps.gov/media/video/view.htm?id=A0B31272-155D-451F-6789248D8761783B) · NPS Video: Blum, Wells, and Wang*

This reel joins several views of the Grand Canyon. Seek to about 45 seconds to find the walls divided into bright and shaded planes. A second jump to the last quarter shows how much the apparent shape of the terrain depends on the hour. Keep an eye on the cuts between camera positions. They are part of the source.

The river and canyon scenes come from the US National Park Service. If you move them into the main Chilean sequence, add a location line at the cut. An audience will readily interpret two adjacent shots as the view from one place.

---

## 4. After dark at Paranal

![A luminous diagonal of stars over the observatory at Paranal](Images/Paranal.jpg)

*[The VLT and the radiant Milky Way](https://www.eso.org/public/images/D5C1091-CC/) · G. Hüdepohl (atacamaphoto.com)/ESO*

The Milky Way crosses the frame at a steeper angle than the ridge. That difference supplies a direction for the eye. Place the photograph in a narrow column and the ridge becomes a line. Open the image in its own tab and the buildings resolve one by one. The word *observatory* can wait until the second sentence.

### Three versions of the opening

**Early draft.** The sky above the observatory is beautiful at night. The sentence is true to the writer's impression and still leaves the reader with very little to see.

**Picture-led draft.** A white band crosses the mountain. The line is brief enough for a slide. It gives no clue about what is happening at the bottom of the frame.

**Print draft.** At the foot of the Milky Way, a row of telescopes looks small enough to lift with one hand. Enlarge the image and the strip of light along the ridge separates into buildings. The longer version depends on the reader being able to look twice.

### A second view of the ridge

![The silhouette of Paranal under a dense band of stars](Images/Ridge.jpg)

*[Paranal beneath the Milky Way](https://www.eso.org/public/images/colosimo-130704-004/) · John Colosimo (colosimophotography.com)/ESO*

A second photograph of the same subject can earn a page by answering a question the first one leaves open. Where does the built world end? How much sky can a photograph hold before the ground stops mattering? Try reading just the two image descriptions. If the descriptions feel interchangeable, name one visible difference in each.

### The close and the distant

![A telescope against a bright star field in a nearly square composition](Images/Observatory.jpg)

*[A Dark Sky Full of Light](https://www.eso.org/public/images/horalek-vst-milky-way/) · P. Horálek/ESO*

The near-square picture reverses the proportions of the lagoon. A square can carry an object with considerable weight at the bottom. It needs a larger vertical allowance on a page. The Word feature uses a smaller reproduction when an image and its full credit must stay together.

The other plates in the image folder extend this comparison. **Horizon** offers another landscape. **Lagoon** and **Carina** are infrared views of astronomical objects. The Lagoon Nebula and Laguna Miscanti share a word in translation. One is a nebula and the other a lake. Keep the two captions distinct.

## 5. A twenty-four second cut

A timeline is easier to discuss when it has a unit. In the following edit, a time means seconds from the beginning of a source clip. Each in point is included and each out point is excluded. The three selected films run at 25 frames per second. The longer location studies above stay available as alternate scenes.

| Clip | In | Out | Duration | End |
| :--- | ---: | ---: | ---: | ---: |
| Twilight | 0.40 | 6.40 | 6.00 | 6.00 |
| Nightfall | 4.00 | 14.00 | 10.00 | 16.00 |
| LaSilla | 6.00 | 14.00 | 8.00 | 24.00 |

### Twilight

![Paranal changes from a distant daytime silhouette to a night view](Films/Twilight.mp4)

*[Distant time-lapse of Paranal](https://www.eso.org/public/videos/uhd_bt_paranal_01/) · ESO/B. Tafreshi*

A fall in mean gray level gives this shot its direction. The very last coded frame is black. A player following the container edit list can omit it. The working cut ends early, so a difference between playback systems at the tail has no effect on the chosen transition.

### Nightfall

![A wide view of the night sky over Paranal](Films/Nightfall.mp4)

*[Night sky revealed over Paranal](https://www.eso.org/public/videos/uhd_bt_paranal_03/) · ESO/B.Tafreshi*

The average remains remarkably close to the same value as the picture changes. Watch the stars near a corner. The motion is apparent there even when a whole-frame statistic barely moves. Keeping ten seconds of this clip gives the eye time to discover the movement.

### La Silla

![The Milky Way passes above the New Technology Telescope](Films/LaSilla.mp4)

*[Milky Way moves over the NTT](https://www.eso.org/public/videos/bt_lasilla2_ntt/) · ESO/B. Tafreshi (twanight.org)*

Eight seconds leave room for the final shot to settle. A fade into a credit screen would change the running time if the cards were added after the cut. The workbook accounts for picture time. Reserve separate time for all of the acknowledgments.

### The one-second experiment

Open **Studio.xlsx** and find the blue cell **E5** on *Cut*. Move the start of Nightfall from 4 to 3. The duration in G5 becomes eleven seconds and the final end point moves from 24 to 25. Undo the change before saving the reference edition.

```text
G5 = F5 - E5
H5 = SUM(G4:G5)
H6 = SUM(G4:G6)
```

The editor has asked for a longer look at the middle shot. The producer can now see the cost of that decision in the same row. To preserve a 24-second total, return one second from either neighboring clip. The choice belongs to the person who can see the cut.

## 6. Reading the numbers

What can a spreadsheet tell us about a moving sky? The first useful answer is a time. Search for the largest absolute change in average gray level, open the corresponding scene and look at the neighboring frames. If the result is a black tail frame, the sheet has just found a boundary in the recording. A viewer might never see that frame.

### From sample to scene

Each full image becomes a 192 × 108 grid of gray values. The mean describes the average of all 20,736 samples. Spread is the population standard deviation. Change compares the current mean with the previous unrounded value. The first row of every clip has a change of zero. The numbers describe pictures as encoded. Exposure, processing and the conversion to gray all stand between these values and any measurement of the sky.

A second pass divides the grid into 24 rectangles. The columns run from A through F. The rows begin at 1 along the upper edge. A single region covers 32 × 27 samples. Combine every region of a frame with equal weight to recover the frame mean within rounding error. The *Regions* sheet contains 27,912 observations.

### Finding a useful frame

The Python file next to the measurements reads the two tables without installing packages. Select a name in the code editor, find the other uses and compare the key in the manifest with the heading in the CSV. The script prints the strongest change in each study film and the share of sampled windows that show their shortcut directly.

```python
"""Find the strongest cuts in Night Shift and audit the window measurements."""

import csv
import json
from collections import Counter
from pathlib import Path

DATA = Path(__file__).resolve().parent


def rows(name):
    with (DATA / name).open(encoding="utf-8", newline="") as stream:
        yield from csv.DictReader(stream)


def strongest_cut(clip, measurements):
    """Return the largest frame-to-frame change in mean gray level."""
    samples = [row for row in measurements if row["Clip"] == clip["name"]]
    if len(samples) != clip["frames"]:
        raise ValueError(f"Missing frames in {clip['name']}")
    return max(samples, key=lambda row: abs(float(row["Change"])))


def inspect_films():
    catalog = json.loads((DATA / "Media.json").read_text(encoding="utf-8"))
    measurements = list(rows("Frames.csv"))
    print("Clip         Frame    Time (s)    Change")
    for asset in catalog:
        if "gray" in asset:
            frame = strongest_cut(asset, measurements)
            print(f"{asset['name']:<12} {int(frame['Frame']):>5} "
                  f"{float(frame['Seconds']):>11.2f} {float(frame['Change']):>9.3f}")


def inspect_layout():
    counts = Counter((row["Kind"], row["Route"]) for row in rows("Layout.csv"))
    print("\nDocument     Title     More    Direct")
    for kind in sorted({kind for kind, _ in counts}):
        direct = counts[kind, "Title"]
        more = counts[kind, "More"]
        print(f"{kind:<10} {direct:>7} {more:>8} {direct / (direct + more):>9.1%}")


if __name__ == "__main__":
    inspect_films()
    inspect_layout()
```

### How to read the frame ledger

Each row below covers a second of source time, including a partial second at the end where needed. **Start** is the first coded frame of the interval. **Min** and **Max** are extrema of the frame means, a different quantity from the darkest or lightest individual sample in the CSV. The last column reports the frame with the largest absolute change in that interval. A large change at the start of a second can reflect the preceding second's final frame.

#### Distant time-lapse of Paranal

Read the early rows from left to right. The light drops quickly and the next second begins at a lower level. The last interval has only two coded frames. Its average is a poor description of what most players show at the end of the shot.

| Second | Start | Count | Min | Mean | Max | Change at |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | 0 | 25 | 48.56 | 64.53 | 93.04 | 1 |
| 1 | 25 | 25 | 41.85 | 43.50 | 47.87 | 31 |
| 2 | 50 | 25 | 40.90 | 41.62 | 42.52 | 53 |
| 3 | 75 | 25 | 40.20 | 40.81 | 41.27 | 79 |
| 4 | 100 | 25 | 39.65 | 40.18 | 40.57 | 101 |
| 5 | 125 | 25 | 39.27 | 39.70 | 40.11 | 137 |
| 6 | 150 | 25 | 39.00 | 39.39 | 39.60 | 154 |
| 7 | 175 | 25 | 38.88 | 39.20 | 39.51 | 185 |
| 8 | 200 | 2 | 0.00 | 18.93 | 37.86 | 201 |

#### Night sky revealed over Paranal

The interval means stay in a narrow band. Compare this with the apparent movement across the sky. A pair of frames with the same average can move the entire distribution of bright points to new positions.

| Second | Start | Count | Min | Mean | Max | Change at |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | 0 | 25 | 51.77 | 52.28 | 53.24 | 7 |
| 1 | 25 | 25 | 51.53 | 51.96 | 52.34 | 37 |
| 2 | 50 | 25 | 51.47 | 52.06 | 52.44 | 72 |
| 3 | 75 | 25 | 51.40 | 51.84 | 52.56 | 78 |
| 4 | 100 | 25 | 51.21 | 51.70 | 52.13 | 111 |
| 5 | 125 | 25 | 50.98 | 51.37 | 51.68 | 126 |
| 6 | 150 | 25 | 50.57 | 50.96 | 51.23 | 165 |
| 7 | 175 | 25 | 50.30 | 50.68 | 50.96 | 182 |
| 8 | 200 | 25 | 50.45 | 50.76 | 50.94 | 204 |
| 9 | 225 | 25 | 50.24 | 50.86 | 51.30 | 226 |
| 10 | 250 | 25 | 50.93 | 51.32 | 51.56 | 251 |
| 11 | 275 | 25 | 51.09 | 51.50 | 51.89 | 276 |
| 12 | 300 | 25 | 51.33 | 51.72 | 51.91 | 304 |
| 13 | 325 | 25 | 51.18 | 51.50 | 51.80 | 331 |
| 14 | 350 | 25 | 51.20 | 51.55 | 51.78 | 372 |
| 15 | 375 | 25 | 51.48 | 51.78 | 52.01 | 379 |
| 16 | 400 | 25 | 51.48 | 52.07 | 52.41 | 401 |
| 17 | 425 | 25 | 51.85 | 52.24 | 52.49 | 426 |
| 18 | 450 | 11 | 51.62 | 52.08 | 52.31 | 454 |

#### Milky Way moves over the NTT

Find the interval containing the brightest frame, then compare the numbers near the end. A fixed structure can anchor the composition through a slow change that would be difficult to describe from either endpoint alone.

| Second | Start | Count | Min | Mean | Max | Change at |
| --- | --- | --- | --- | --- | --- | --- |
| 0 | 0 | 25 | 57.44 | 57.88 | 58.38 | 16 |
| 1 | 25 | 25 | 58.01 | 58.68 | 59.20 | 31 |
| 2 | 50 | 25 | 58.69 | 59.10 | 59.47 | 62 |
| 3 | 75 | 25 | 58.30 | 58.93 | 59.28 | 89 |
| 4 | 100 | 25 | 58.07 | 58.46 | 58.89 | 115 |
| 5 | 125 | 25 | 57.93 | 58.36 | 58.74 | 143 |
| 6 | 150 | 25 | 57.30 | 57.77 | 58.11 | 159 |
| 7 | 175 | 25 | 56.77 | 57.37 | 57.67 | 186 |
| 8 | 200 | 25 | 56.28 | 56.70 | 57.00 | 201 |
| 9 | 225 | 25 | 55.80 | 56.20 | 56.60 | 239 |
| 10 | 250 | 25 | 55.35 | 55.69 | 55.89 | 254 |
| 11 | 275 | 25 | 54.75 | 55.20 | 55.58 | 290 |
| 12 | 300 | 25 | 54.32 | 54.77 | 55.14 | 318 |
| 13 | 325 | 25 | 54.13 | 54.53 | 54.80 | 330 |
| 14 | 350 | 25 | 54.02 | 54.35 | 54.54 | 374 |
| 15 | 375 | 25 | 53.73 | 54.12 | 54.37 | 384 |
| 16 | 400 | 25 | 53.27 | 53.64 | 53.90 | 416 |
| 17 | 425 | 25 | 53.06 | 53.36 | 53.62 | 430 |
| 18 | 450 | 25 | 51.42 | 52.46 | 53.29 | 462 |
| 19 | 475 | 25 | 52.46 | 52.84 | 53.13 | 475 |

## 7. The writing desk

Open the existing Markdown guide in reading view. Select the phrase *a moving sky* and copy it. The selection leaves the page in reading view. Move to the title and choose the pencil when it is time to change the words. The book returns to the reading layout. Drafts in a second tab can remain in another mode.

### A small editing exercise

- [x] Give each location a specific name.
- [x] Check the dimensions of each still against its catalog record.
- [x] Keep the picture cut and the screen credits on separate clocks.
- [ ] Read the caption aloud while the sky is moving.
- [ ] Check the last line on the screen in the actual room.
- [ ] Return E5 to its reference value before sharing the workbook.

In live editing, enter a line of code. The fence becomes available for editing when the caret enters the block. Move away to read the result. Use the language label to change the opening fence. Copying the block gives you the contents. Use **Command + /** on macOS or **Ctrl + /** on other desktops to inspect the source while editing.

### An editor's margin

> The first draft called this a film of a single night.
>
> > The sequence moves between observatories, several cameras and two countries in the alternate reel. Keep the location with each change of view.
>
> The new title leaves room for that movement.

A title can say ~~One Night at Paranal~~ **Night Shift**. A subhead can carry *a field guide for landscape editors*. A file reference like `Films/Cloudscape.mp4` stays distinct from its display title. In a literal example, write \*stars\* with the punctuation visible. A table cell can hold a compact interval like `[4, 14)`.

### Three levels of detail

1. The **story** is the movement from water to sky.
   1. The lake establishes a surface.
   2. The sunset puts that surface in motion.
   3. A distant observatory holds the final frame in place.
2. The **evidence** is the collection of photographs, source clips and measurements.
   - The catalog carries attribution and file identity.
   - The frame ledger describes the sampled pictures.
3. The **delivery** changes with the audience.
   - A reader can pause on a page.
   - An audience shares the pace of the presenter.

### The same idea in several languages

The examples below are source text. Copy them into a suitable tool when you need a diagram, a calculation or a query. A correct code example is useful even to a reader who stays in the document. Each one describes a real relationship in this project.

A catalog entry retains the source even when the local filename is short.

```json
{
  "file": "Films/Sunset.mp4",
  "name": "Sunset",
  "title": "Sunset at Paranal Observatory",
  "credit": "ESO/B. Tafreshi",
  "source": "https://www.eso.org/public/videos/pao-sunsetclouds/",
  "download": "https://cdn.eso.org/videos/ultra_hd/pao-sunsetclouds.mp4",
  "license": "https://creativecommons.org/licenses/by/4.0/",
  "bytes": 42214072,
  "sha256": "cda37fe3dd43b813b9b55be4c1d628241f83f6f7334faeb69e8a4f9570ab50c7",
  "width": 3840,
  "height": 2160,
  "fps": 25.0,
  "frames": 266,
  "seconds": 10.64
}
```

An editor can pass the three cut decisions to another person as a small list.

```yaml
project: Night Shift
units: seconds
fps: 25
cuts:
  - {file: Twilight.mp4, in: 0.4, out: 6.4}
  - {file: Nightfall.mp4, in: 4, out: 14}
  - {file: LaSilla.mp4, in: 6, out: 14}
```

With Frames.csv imported into a table named frames, this query computes one range per clip.

```sql
SELECT Clip, COUNT(*) AS frame_count,
       ROUND(MIN(Mean), 3) AS low,
       ROUND(MAX(Mean), 3) AS high
FROM frames
GROUP BY Clip
ORDER BY high - low DESC;
```

The end point is the sum of the intervals. The first interval begins ten frames after the start of Twilight.

```javascript
const cuts = [[10, 160], [100, 350], [150, 350]]
const frames = cuts.reduce((sum, [a, b]) => sum + b - a, 0)
console.log(frames / 25)
```

A web edition can keep the film and its credit together in one figure.

```html
<figure>
  <video controls preload="metadata" src="Films/Sunset.mp4"></video>
  <figcaption>Sunset at Paranal Observatory · ESO/B. Tafreshi</figcaption>
</figure>
```

The panoramic image can shrink with its column while preserving the original proportions.

```css
figure { margin: 2rem auto; max-width: 48rem; }
figure img, figure video { width: 100%; height: auto; }
figcaption { font: italic 1rem/1.45 Georgia, serif; }
```

The print feature and the screening share a source. Either one can be revised independently.

```mermaid
flowchart LR
    A[Media ledger] --> B[Field notes]
    B --> C[Print feature]
    B --> D[Screening]
    E[Frame data] --> F[Workbook]
    F --> D
```

An equal weight for every pixel gives the mean of a reduced frame.

```latex
\mu_t = \frac{1}{192 \cdot 108}
        \sum_{y=1}^{108}\sum_{x=1}^{192} I_t(x,y)
\qquad \Delta_t = \mu_t - \mu_{t-1}
```

From a source checkout, the following commands open the guide and run the independent summary.

```bash
./silkpane test_file/Silkpane.md
python3 test_file/Data/Explore.py
```

## 8. A feature for paper

The Word edition uses the same materials with a different rhythm. A printed photograph has a fixed relation to the sentence below it. A reader who turns the page may lose the reference. Give the new spread a noun in its first line. *Cloud* can carry a thought from one page to the next more reliably than *it*.

### Where a paragraph should end

Write one paragraph that brings the eye down to the road, another that takes it up to the cloud. Put a short sentence between them. In a live edit, select just that sentence and change its emphasis. Double-check the selection before formatting. A change to a whole paragraph can be difficult to notice until the text wraps at a different width.

### The tiny title bar

On a wide Word window, reveal **Format** in the title area. On a narrower window, look inside **More** for the same command. A long filename and a sidebar can both change how much room is left. The table below reports one controlled sweep. A width is the first sampled window where the named shortcut appeared in the title area. Measurements start at 720 points and proceed in twelve-point steps.

A value of 720 means the control was already present at the beginning of the sweep. Left and right refer to the side reserved for window controls. The two synthetic titles are *Field* and *Night Shift Editorial Review December*, each with the appropriate extension.

#### Word · Format

| Title | Sidebar | Buttons | Window | Pane | Of 61 |
| --- | --- | --- | --- | --- | --- |
| Field | Closed | Left | 720 | 720 | 61 |
| Field | Closed | Right | 720 | 720 | 61 |
| Field | Open | Left | 720 | 450 | 61 |
| Field | Open | Right | 972 | 702 | 40 |
| Long | Closed | Left | 720 | 720 | 61 |
| Long | Closed | Right | 900 | 900 | 46 |
| Long | Open | Left | 900 | 630 | 46 |
| Long | Open | Right | 1176 | 906 | 23 |

#### Excel · Format

| Title | Sidebar | Buttons | Window | Pane | Of 61 |
| --- | --- | --- | --- | --- | --- |
| Field | Closed | Left | 720 | 720 | 61 |
| Field | Closed | Right | 720 | 720 | 61 |
| Field | Open | Left | 720 | 450 | 61 |
| Field | Open | Right | 972 | 702 | 40 |
| Long | Closed | Left | 720 | 720 | 61 |
| Long | Closed | Right | 900 | 900 | 46 |
| Long | Open | Left | 888 | 618 | 47 |
| Long | Open | Right | 1164 | 894 | 24 |

#### CSV · Table

| Title | Sidebar | Buttons | Window | Pane | Of 61 |
| --- | --- | --- | --- | --- | --- |
| Field | Closed | Left | 720 | 720 | 61 |
| Field | Closed | Right | 720 | 720 | 61 |
| Field | Open | Left | 720 | 450 | 61 |
| Field | Open | Right | 972 | 702 | 40 |
| Long | Closed | Left | 720 | 720 | 61 |
| Long | Closed | Right | 900 | 900 | 46 |
| Long | Open | Left | 888 | 618 | 47 |
| Long | Open | Right | 1164 | 894 | 24 |

#### PDF · Pages

| Title | Sidebar | Buttons | Window | Pane | Of 61 |
| --- | --- | --- | --- | --- | --- |
| Field | Closed | Left | 720 | 720 | 61 |
| Field | Closed | Right | 720 | 720 | 61 |
| Field | Open | Left | 720 | 450 | 61 |
| Field | Open | Right | 972 | 702 | 40 |
| Long | Closed | Left | 720 | 720 | 61 |
| Long | Closed | Right | 900 | 900 | 46 |
| Long | Open | Left | 888 | 618 | 47 |
| Long | Open | Right | 1164 | 894 | 24 |

#### Slides · Present

| Title | Sidebar | Buttons | Window | Pane | Of 61 |
| --- | --- | --- | --- | --- | --- |
| Field | Closed | Left | 720 | 720 | 61 |
| Field | Closed | Right | 720 | 720 | 61 |
| Field | Open | Left | 720 | 450 | 61 |
| Field | Open | Right | 972 | 702 | 40 |
| Long | Closed | Left | 720 | 720 | 61 |
| Long | Closed | Right | 900 | 900 | 46 |
| Long | Open | Left | 900 | 630 | 46 |
| Long | Open | Right | 1176 | 906 | 23 |

## 9. A page at the width of a window

A PDF can feel like a printed sheet resting on a desk. In *Fit to Width* the widest visible paper should meet the left and right edges of the reading area. The margins set by the author are still part of the page. In this paper the running heads, column margins and space below a figure belong to the design.

The reference document for the geometry study has a widest displayed page of 640 points. With a clear width of 721 points the scale is 721 / 640, or 1.1265625. A permanent scroll bar can occupy part of that width. A sidebar changes it again. A phone-sized photograph would be a poor test of this interaction because its own border could hide a small gap.

The **Releases** sheet includes a simple model for these changes. Type a new width in the model and compare the resulting scale with the interactive paper. A model using the whole outer window will drift as soon as a sidebar appears. Look for the left edge of the paper and the right edge of the available space together.

### A small release budget

The same sheet records six executables built from a single revision with Go 1.27.5. The release check uses a strict upper bound of 15,000,000 bytes. Each row describes one build. A change in compiler, flags or dependencies can move the result.

| System | CPU | Bytes | Room to limit |
| --- | --- | --- | --- |
| darwin | amd64 | 14,997,584 | 2,416 |
| darwin | arm64 | 14,249,922 | 750,078 |
| linux | amd64 | 14,889,223 | 110,777 |
| linux | arm64 | 13,500,679 | 1,499,321 |
| windows | amd64 | 14,966,272 | 33,728 |
| windows | arm64 | 13,774,848 | 1,225,152 |

Apple's Intel target comes closest to the ceiling in this build. A reader interested in that narrow margin can open the Makefile and compare the target-specific compiler flags. Package size is a storage measure. Application launch time, scrolling speed and memory use need separate experiments.

## 10. A screening in three acts

**First light.** Let the lake fill the frame for the length of a comfortable breath. The presenter can introduce Silkpane by opening the source photograph straight from the guide. There is no need to name every file type yet. Give the room a reason to look closer.

**Change of light.** Switch to the workbook. Move a single boundary, read the new running time and undo the edit. The audience has watched one decision travel through a formula. The numbers should disappear before the speaker starts explaining the sky.

**Last light.** Start the sunset from the presentation. The play button opens the embedded copy in a video tab. Choose Back or press Esc to return. The original 4K scene can be opened on its own for a full-size screening. End on the credit screen with enough time for the complete lines to be read.

### Notes from the projection desk

- Put the presentation on the machine that will run it before the event.
- Open the embedded movie at least once with the network disconnected.
- Look at the darkest ridge from the back of the room.
- Keep the sound off for these silent landscape studies. Record narration separately if needed.
- Leave the cursor outside the credit line and let the final frame hold.

---

## 11. Inside Silkpane

What actually changes when the pencil becomes a book? How does a small video in an article acquire a place of its own? These notes pair a visible action with the part of the Go implementation that handles it. Each passage is an extract from the revision used for this edition. Follow the linked file to see the surrounding declarations, imports and tests.

Read one pair at a time. Try the action first, write down the first surprising detail, then expand the source. A reader with no interest in implementation can skip directly to the location index.

### 11.1  The filename chooses a view

Follow a CSV file into the spreadsheet branch and a JSON file into the text editor. The classification happens before either file has put a pixel on the screen. Compare that result with a JPEG and ask which commands the application should offer on a photograph.

[Read doc.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/doc.go)

```go
func DetectKind(path string) DocKind {
	if isVideoPath(path) {
		return KindVideo
	}
	if isPicturePath(path) {
		return KindImage
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown":
		return KindMarkdown
	case ".docx":
		return KindWord
	case ".xlsx", ".xlsm", ".csv", ".tsv":
		return KindExcel
	case ".pptx":
		return KindPPT
	case ".pdf":
		return KindPDF
	}
	return KindCode
}
```

```go
func (k DocKind) Badge() string {
	switch k {
	case KindVideo:
		return "VIDEO"
	case KindImage:
		return "IMG"
	case KindMarkdown:
		return "MD"
	case KindWord:
		return "DOCX"
	case KindExcel:
		return "XLSX"
	case KindPPT:
		return "PPTX"
	case KindPDF:
		return "PDF"
	case KindCode:
		return "CODE"
	default:
		return "FILE"
	}
}
```

```go
func (d *TabDoc) canSave() bool {
	return d != nil && d.Kind != KindPDF && d.Kind != KindVideo && d.LargeText == nil && (d.Kind != KindImage || d.Editor != nil)
}
```

```go
func (d *TabDoc) canExport() bool {
	return d != nil && d.Kind != KindPDF && d.Kind != KindImage && d.Kind != KindVideo
}
```

### 11.2  Opening the working folder

The sidebar is a view of a directory. Look for the boundary between ordering a directory and selecting the rows that can be drawn. Collapsing a folder should shorten the second list without changing the first. Try that with Films while the Markdown tab stays open.

[Read workspace.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/workspace.go)

```go
func (a *App) OpenFolder(dir string) {
	path, err := filepath.Abs(dir)
	if err == nil {
		var st os.FileInfo
		st, err = os.Stat(path)
		if err == nil && !st.IsDir() {
			err = fmt.Errorf("%s is not a folder", path)
		}
	}
	if err != nil {
		a.fail(err.Error())
		a.refreshWindow()
		return
	}
	a.setWorkspace(path)
	a.outlineOpen = false
	a.folderMenuOpen = false
	a.showSidebar = true
	a.searchOpen = false
	a.statusNote = ""
	a.refreshWindow()
}
```

```go
func (o workspaceOrder) sort(entries []*fsEntry) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if !o.mixed && a.IsDir != b.IsDir {
			return a.IsDir
		}
		if o.byDate && a.modified != b.modified {
			return a.modified < b.modified
		}
		x, y := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if x == y {
			return a.Path < b.Path
		}
		return x < y
	})
}
```

```go
func (o workspaceOrder) readDirectory(path string, depth int) ([]*fsEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]*fsEntry, 0, len(entries))
	for _, e := range entries {
		if e.Name() == ".git" || e.Name() == ".DS_Store" {
			continue
		}
		entry := &fsEntry{Path: filepath.Join(path, e.Name()), Name: e.Name(), IsDir: e.IsDir(), Depth: depth}
		if o.byDate {
			if st, err := e.Info(); err == nil {
				entry.modified = st.ModTime().UnixNano()
			}
		}
		out = append(out, entry)
	}
	o.sort(out)
	return out, nil
}
```

```go
func (w *workspaceTree) visible(wake func()) []*fsEntry {
	pending := w.pending[:0]
	for _, job := range w.pending {
		select {
		case r := <-job.done:
			job.dir.Children, job.dir.Loaded = r.entries, true
			if r.err != nil {
				w.err = r.err
			}
			for _, e := range r.entries {
				e.Expanded = e.IsDir && w.expanded[e.Path]
			}
			w.rows = nil
		default:
			pending = append(pending, job)
		}
	}
	w.pending = pending
	if w.rows == nil && w.root != nil {
		w.rows = []*fsEntry{w.root}
		var visit func(*fsEntry)
		visit = func(dir *fsEntry) {
			if !dir.Loaded {
				w.load(dir, wake)
				return
			}
			for _, e := range dir.Children {
				w.rows = append(w.rows, e)
				if e.Expanded {
					visit(e)
				}
			}
		}
		if w.root.Expanded {
			visit(w.root)
		}
		if w.index == nil {
			w.matches = nil
		}
	}
	return w.rows
}
```

### 11.3  The life of a tab

An open file has identity across several user actions. Open the same path from the sidebar and from a document. A second copy of a dirty tab would create two places to make conflicting decisions. Look for the moment the application can safely reuse an existing view.

[Read app.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/app.go)

```go
func (a *App) openPath(path string, replace bool) {
	if path == "" {
		return
	}
	abs, err := filepath.Abs(path)
	if err == nil {
		path = abs
	}
	if info, statErr := os.Stat(path); statErr == nil {
		if info.IsDir() {
			a.OpenFolder(path)
			return
		}
		if !info.Mode().IsRegular() {
			a.openError(path, "Cannot open "+path)
			a.refreshWindow()
			return
		}
	}
	// Focus existing tab if already open.
	for i, t := range a.tabs {
		if t.Path == path {
			a.activeIdx = i
			a.refreshWindow()
			return
		}
	}
	doc, err := openDocument(a.allocID(), path, a.refreshWindow, a.Win != nil)
	if err != nil {
		a.openError(path, fmt.Sprintf("Open failed: %v", err))
		a.refreshWindow()
		return
	}
	if a.retryPath == path {
		a.failure, a.retryPath, a.failedDoc = "", "", nil
	}
	if a.workspaceRoot == "" {
		a.setWorkspace(filepath.Dir(path))
	}
	a.statusNote = ""
	if active := a.activeDoc(); replace && active != nil && a.canReplace(active) {
		if active.Kind == KindPDF {
			a.pdfHost.detach()
		}
		if active == a.failedDoc {
			a.failedDoc = nil
			a.failure = ""
		}
		active.Close()
		a.tabs[a.activeIdx] = doc
	} else {
		a.tabs = append(a.tabs, doc)
		a.activeIdx = len(a.tabs) - 1
	}
	a.syncDocumentState()
	a.refreshWindow()
}
```

```go
func (a *App) canReplace(active *TabDoc) bool {
	// Inline editors can still hold the last edit when the sidebar gets the click.
	active.finishCell(true)
	active.finishInline(true)
	if active.Editor != nil && active.Editor.Buffer.Modified() {
		active.Dirty = true
	}
	if !active.Dirty {
		return true
	}
	if active.Path == "" {
		return active.Editor != nil && active.Editor.Buffer.Version() == 0 && active.Editor.Buffer.Len() == 0
	}
	if active.Kind == KindPDF {
		return false
	}
	if err := active.Save(active.Path); err != nil {
		a.saveError(active, err)
		return false
	}
	return true
}
```

```go
func (a *App) dropTab(idx int) {
	if a.tabs[idx].Kind == KindPDF && idx == a.activeIdx {
		a.pdfHost.detach()
	}
	if a.failedDoc == a.tabs[idx] {
		a.failedDoc = nil
		a.failure = ""
	}
	parent := 0
	if v := a.tabs[idx].video; idx == a.activeIdx && v != nil && v.clip != nil {
		parent = v.clip.parent
	}
	a.tabs[idx].Close()
	a.tabs = append(a.tabs[:idx], a.tabs[idx+1:]...)
	if idx < a.activeIdx {
		a.activeIdx--
	} else if a.activeIdx >= len(a.tabs) {
		a.activeIdx = len(a.tabs) - 1
	}
	if parent != 0 {
		for i, d := range a.tabs {
			if d.ID == parent {
				a.activeIdx = i
				break
			}
		}
	}
	a.syncDocumentState()
	a.refreshWindow()
}
```

### 11.4  From a document to an outline

A heading in the guide has a line number. A slide in the presentation has a place in the deck. Both appear as one row in the outline. The switch over document kind is a useful place to see the difference between a navigation label and the destination behind it.

[Read sidebar.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/sidebar.go)

```go
func (d *TabDoc) outlineHeadings() []mdeng.Heading {
	if !d.hasOutline() {
		return nil
	}
	var version uint64
	if d.Editor != nil {
		version = d.Editor.Buffer.Version()
	} else if d.WordRT != nil {
		version = d.WordRT.Version()
	}
	if d.headings != nil && d.navVersion == version {
		return d.headings
	}
	d.navVersion = version
	d.headings = []mdeng.Heading{}
	add := func(i, level int, name string) {
		if name = strings.TrimSpace(name); name != "" {
			d.headings = append(d.headings, mdeng.Heading{Line: i, Level: level, Text: name})
		}
	}
	switch d.Kind {
	case KindMarkdown:
		d.headings = append(d.headings, mdeng.ExtractOutline(d.Editor.Buffer.String())...)
	case KindWord:
		for pos, p := range d.WordRT.Text().Paragraphs() {
			if p.Style.Heading == 0 {
				continue
			}
			var name strings.Builder
			for _, r := range p.Runs {
				name.WriteString(r.Text)
			}
			add(pos, p.Style.Heading, name.String())
		}
	case KindExcel:
		for i, s := range d.Workbook.Sheets {
			if !s.Hidden {
				add(i, 1, s.Name)
			}
		}
	case KindPPT:
		for i := range d.Deck.Slides {
			add(i, 1, fmt.Sprintf("Slide %d", i+1))
		}
	case KindPDF:
		n := fallbackPDFPageCount(d)
		if d.PDFNative != nil {
			n = d.PDFNative.pageCount
		}
		for i := range n {
			add(i, 1, fmt.Sprintf("Page %d", i+1))
		}
	case KindCode:
		for i := range d.Editor.Buffer.LineCount() {
			line := strings.TrimSpace(d.Editor.Buffer.Line(i))
			for _, prefix := range []string{"func ", "type ", "class ", "function ", "def ", "fn ", "struct ", "interface ", "export function ", "async def "} {
				if strings.HasPrefix(line, prefix) {
					add(i, 1, strings.TrimSuffix(line, "{"))
					break
				}
			}
		}
	}
	return d.headings
}
```

```go
func (a *App) navigate(d *TabDoc, i int) {
	switch d.Kind {
	case KindWord:
		d.WordRT.SetSelection(i, i)
		d.focusEditor = true
	case KindExcel:
		d.switchSheet(i)
	case KindPPT:
		d.selectSlide(i)
	case KindPDF:
		if d.PDFNative != nil {
			a.pdfHost.goPage(i)
		} else if i < len(d.pageOffsets) {
			d.PDFScroll.Y = d.pageOffsets[i] - 12
		}
	default:
		if d.Kind == KindMarkdown && d.MDMode == mdReading {
			d.revealMarkdownLine(i)
			break
		}
		d.Editor.GoTo(editor.Pos{Line: i})
		first, last := d.Editor.VisibleLines()
		if d.Editor.FitContent && (i <= first || i >= last) {
			d.pageScroll.Y = float32(d.Editor.LineTop(i))
		}
	}
	a.outlinePopoverOpen = false
}
```

### 11.5  A pencil and a book

The editor records whether the buffer is read-only. The layout also needs to remember where the reader was. A paragraph can be three lines in the source and ten lines on a narrow page. The position saved before switching is a hint for the next view.

[Read markdown_reader.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/markdown_reader.go)

```go
func (d *TabDoc) setMarkdownReading(reading bool) {
	d.Editor.ReadOnly = reading
	d.MDMode = mdLive
	if reading {
		d.MDMode = mdReading
	} else {
		d.findOpen, d.findFocus = false, false
	}
}
```

```go
func (d *TabDoc) toggleMarkdownReading() {
	p := &d.mdPosition
	p.y, p.maxY = d.pageScroll.Y, d.pageScroll.MaxY
	if d.MDMode == mdSplit {
		p.y = float32(d.Editor.ScrollY())
		p.maxY = float32(d.Editor.LineTop(d.Editor.Buffer.LineCount()) - d.Editor.ViewportHeight())
	}
	p.restore = d.MDMode == mdReading || p.y > 0
	d.pageScroll.Y = p.y
	d.setMarkdownReading(d.MDMode != mdReading)
}
```

```go
func centeredMarkdown(c *ui.Context, d *TabDoc, pal theme.Palette, content func(*ui.Context, float32)) {
	scroll := ui.Scroll(c).Height(0).Grow(1).FillWidth().AlignItems(ui.Center).Background(pal.PaperBg)
	viewport := scroll.Bounds()
	scroll.Children(func() {
		col := ui.Column(c).FillWidth().MaxWidth(readingWidth+72).Shrink(0).Padding(24, 36, 100, 36)
		d.mdPosition.origin = col.Bounds().Y
		col.Children(func() { content(c, max(0, viewport.H-24-100)) })
	})
	// Bounds and scroll extents describe the last committed layout. Wait for
	// the destination view to have its own metrics before translating offsets.
	if viewport.W == 0 {
		c.Invalidate()
	} else if d.mdPosition.restore {
		d.restoreMarkdownPosition(viewport.H)
	}
	scroll.TrackScroll(&d.pageScroll)
}
```

### 11.6  Keeping a place in a long chapter

Find the first line after the long tables in this chapter. Move between reading and editing. The useful reference is the paragraph near the top of the viewport. Matching a percentage of the full scroll distance would lose the effect of pictures above it.

[Read markdown_reader.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/markdown_reader.go)

```go
func (d *TabDoc) markReaderBlock(c *ui.Context, md *parser.Document, i int) {
	b := md.Block(i)
	if b.Parent != 0 && b.Kind != parser.Heading {
		return
	}
	mark := ui.Box(c).Absolute().Top(0).Bottom(0).Left(-9).Width(3).IgnoreInput(true)
	p := &d.mdPosition
	top := mark.Bounds().Y - p.origin - 24
	p.blocks = append(p.blocks, markdownBlockPosition{b.Start, top})
	if d.findOpen && d.matchCount > 0 {
		if offset := d.Editor.Cursor(); offset >= b.Start && offset < b.End {
			mark.Background(c.Theme().Accent).Radius(1.5)
		}
	}
}
```

```go
func (d *TabDoc) restoreMarkdownPosition(height float32) {
	p, st := &d.mdPosition, d.Editor
	p.restore = false
	reading := d.MDMode == mdReading
	point := func(i int) (float32, float32) {
		if i == len(p.blocks) {
			return p.maxY, d.pageScroll.MaxY
		}
		b := p.blocks[i]
		top := float32(st.LineTop(st.Buffer.Pos(b.offset).Line))
		if reading {
			return top, b.top
		}
		return b.top, top
	}
	n := len(p.blocks)
	i := sort.Search(n, func(i int) bool { y, _ := point(i); return y > p.y })
	var a, b float32
	if i > 0 {
		a, b = point(i - 1)
	}
	x, y := point(i)
	target := b + (p.y-a)*(y-b)/max(1, x-a)
	if p.y <= 0 {
		target = 0
	} else if p.y >= p.maxY {
		target = d.pageScroll.MaxY
	}
	target = max(0, min(target, d.pageScroll.MaxY))
	d.pageScroll.Y = target
	if !reading {
		// Do not type at a stale caret far outside the page just being read.
		caret, ok := st.Rect(st.Cursor())
		if !ok || caret.Y+24 < target || caret.Y+24+caret.H > target+height {
			line := sort.Search(st.Buffer.LineCount(), func(i int) bool { return float32(st.LineTop(i)) >= target })
			off := st.Buffer.Offset(editor.Pos{Line: min(line, st.Buffer.LineCount()-1)})
			st.Select(off, off)
		}
	}
}
```

```go
func (d *TabDoc) revealMarkdownLine(line int) {
	off := d.Editor.Buffer.Offset(editor.Pos{Line: line})
	d.revealMarkdownOffset(off)
}
```

```go
func (d *TabDoc) revealMarkdownOffset(off int) {
	d.Editor.Select(off, off)
	d.mdPosition.restore = false
	blocks := d.mdPosition.blocks
	i := sort.Search(len(blocks), func(i int) bool { return blocks[i].offset > off })
	if i > 0 {
		d.pageScroll.Y = blocks[i-1].top
	}
}
```

### 11.7  A picture beside its source

A relative path is the link between a sentence and a file on disk. Notice the separate limits on the path and on decoded pixels. The former keeps a reference within the working tree. The latter lets many photographs coexist without requesting every full-size pixel at once.

[Read markdown_images.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/markdown_images.go)

```go
func (m *markdownImages) relativePath(dest string, extensions []string) (string, error) {
	u, err := url.Parse(dest)
	if m.dir == "" || err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" ||
		strings.HasPrefix(u.Path, "/") || strings.ContainsAny(u.Path, ":\\\x00") || !slices.Contains(extensions, pictureExt(u.Path)) {
		return "", os.ErrNotExist
	}
	path := filepath.Join(m.dir, filepath.FromSlash(u.Path))
	rel, err := filepath.Rel(m.root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", os.ErrPermission
	}
	return rel, nil
}
```

```go
func (m *markdownImages) load(dest string) (ui.ImageSource, error) {
	const maxPixels = 16 << 20 // 64 MiB of RGBA thumbnail pixels
	path, err := m.localPath(dest)
	if err != nil {
		return nil, err
	}
	// MyGo starts a goroutine per destination. Check the remaining budget
	// after waiting, so a long document can't queue unbounded full decodes.
	m.loadMu.Lock()
	defer m.loadMu.Unlock()
	left := maxPixels - m.pixels
	if left < 128*128 || pictureExt(path) == "svg" && left < 512*512 {
		return nil, os.ErrInvalid
	}
	size := min(int(readingWidth*2), int(math.Sqrt(float64(left))))
	src, err := (pictureRequest{path: path, root: m.root, thumbnail: size}).decode(m.ctx)
	if err != nil {
		return nil, err
	}
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return nil, os.ErrInvalid
	}
	cost := max(int64(w*h), 128*128)
	if _, svg := src.(*ui.SVG); svg {
		cost = 512 * 512
	}
	m.pixels += cost
	m.loaded.Store(dest, markdownThumbnail{filepath.Join(m.root, path), src})
	return src, nil
}
```

```go
func standaloneImage(d *parser.Document, i int) string {
	if d.Block(i).Kind == parser.Paragraph {
		if in := d.Inlines(i); len(in) > 0 && in[0].Kind == parser.Image && in[0].Next == len(in) {
			return in[0].Dest
		}
	}
	return ""
}
```

### 11.8  One movie in the article

A short path in the guide reaches a local video. Follow the code that distinguishes an inline preview from an ordinary image. Move to a second clip and compare the behavior with the state kept for the first.

[Read markdown_video.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/markdown_video.go)

```go
func (m *markdownImages) stopVideo() {
	if m.preview != nil && m.preview.player != nil {
		m.preview.player.Close()
	}
	m.preview = nil
}
```

```go
func (m *markdownImages) videoPath(dest string) string {
	if dest == "" {
		return ""
	}
	rel, _ := m.relativePath(dest, videoExtensions)
	return rel
}
```

```go
func (m *markdownImages) resolveVideo(rel string) (string, error) {
	root, err := filepath.EvalSymlinks(m.root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, rel))
	if err != nil {
		return "", err
	}
	target, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(target) || !isVideoPath(path) {
		return "", os.ErrPermission
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", os.ErrNotExist
	}
	return path, nil
}
```

```go
func (m *markdownImages) videoBlock(c *ui.Context, index int, rel string, open func(string)) {
	name := filepath.Base(rel)
	v := m.preview
	if v == nil || v.index != index || v.rel != rel {
		btn := ui.ButtonBase(c).Label("Play "+name).KeepFocus().AlignSelf(ui.Start).MaxWidthPercent(100).
			Padding(8, 12).Gap(8).AlignItems(ui.Center).Radius(8).Background(ui.RGB(240, 243, 248)).Cursor(ui.CursorPointer)
		btn.Children(func() {
			ui.Text(c, "▶").FontSize(12).TextColor(ui.RGB(37, 94, 211))
			ui.Text(c, name).SingleLine().TruncateMiddle().FontSize(14)
		})
		if btn.Clicked() {
			m.stopVideo()
			v = &markdownVideo{index: index, rel: rel, visible: true}
			m.preview = v
			v.path, v.err = m.resolveVideo(rel)
			if v.err == nil {
				v.player, v.err = video.Open(v.path)
			}
			c.Invalidate()
		}
		return
	}
	v.visible = true
	p := v.player
	if p != nil && p.Err() != nil {
		v.err = p.Err()
		p.Close()
		v.player, p = nil, nil
	}
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		if p != nil {
			ui.Video(c, p).FillWidth().Height(220).Fit(ui.Contain).Radius(8).Background(ui.RGB(18, 19, 21)).Label(name)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			if p == nil {
				ui.Text(c, "Video unavailable").Grow(1).Width(0).FontSize(13).Tooltip(v.err.Error())
			} else {
				action := "Play"
				if p.Playing() {
					action = "Pause"
				}
				if videoButton(c, action, "").Clicked() {
					togglePlayback(p)
				}
				videoTimeline(c, p)
			}
			if v.path != "" && ui.Button(c, "Open in tab").KeepFocus().Clicked() {
				m.stopVideo()
				open(v.path)
			}
			if ui.Button(c, "Close").KeepFocus().Clicked() {
				m.stopVideo()
				c.Invalidate()
			}
		})
	})
}
```

### 11.9  At the edge of a bitmap

Choose a detail near the edge of the lake and enlarge it. A zoom anchored to a point has to account for both scale and offset. The boundary code becomes particularly clear when one dimension of the picture is smaller than the available window.

[Read view_picture.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/view_picture.go)

```go
func (v *pictureView) maxZoom() float32 {
	// MyGo rasterizes SVGs at the displayed size, up to 4096 device pixels.
	if _, ok := v.src.(*ui.SVG); ok {
		return min(16, 4095/max(v.w, v.h)) / v.screenScale
	}
	return 16 / v.screenScale
}
```

```go
func (v *pictureView) fitWindow() {
	v.fit = true
	v.layout(v.areaW, v.areaH, v.screenScale)
	v.reveal = time.Now().Add(1200 * time.Millisecond)
}
```

```go
func (v *pictureView) clamp() {
	halfX := max(0, (v.w*v.zoom-v.areaW)/2)
	halfY := max(0, (v.h*v.zoom-v.areaH)/2)
	v.dx = min(halfX, max(-halfX, v.dx))
	v.dy = min(halfY, max(-halfY, v.dy))
}
```

```go
func (v *pictureView) layout(w, h, scale float32) {
	v.areaW, v.areaH = w, h
	v.screenScale = max(scale, 1)
	if v.fit || v.zoom <= 0 {
		v.zoom = min(1, max(1, w-48)/v.w, max(1, h-48)/v.h)
		v.dx, v.dy = 0, 0
	}
	v.zoom = min(v.zoom, v.maxZoom())
	v.clamp()
}
```

```go
func (v *pictureView) at(x, y, z float32) {
	if v.zoom <= 0 || !(z > 0) {
		return
	}
	z = max(.01/v.screenScale, min(z, v.maxZoom()))
	r := z / v.zoom
	v.fit = false
	v.dx = (x-v.areaW/2)*(1-r) + v.dx*r
	v.dy = (y-v.areaH/2)*(1-r) + v.dy*r
	v.zoom = z
	v.clamp()
	v.reveal = time.Now().Add(1200 * time.Millisecond)
}
```

### 11.10  The video clock

A seek translates horizontal position into a duration. Read the clock formatting alongside the timeline. A human-readable clock is intentionally much less precise than the frame ledger in the workbook. The two views support different decisions.

[Read view_video.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/view_video.go)

```go
func videoClock(d time.Duration) string {
	s := int(max(0, d) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
```

```go
func togglePlayback(p *ui.VideoPlayer) {
	if p.Playing() {
		p.Pause()
	} else {
		p.Play()
	}
}
```

```go
func (a *App) toggleVideoScreen(d *TabDoc) {
	d.Presenting = !d.Presenting
	if a.Win != nil {
		if d.Presenting {
			a.videoOwnsScreen = !a.Win.IsFullScreen()
			if a.videoOwnsScreen {
				a.Win.SetFullScreen(true)
			}
		} else if a.videoOwnsScreen {
			a.Win.SetFullScreen(false)
			a.videoOwnsScreen = false
		}
	}
	a.refreshWindow()
}
```

```go
func videoTimeline(c *ui.Context, p *ui.VideoPlayer) {
	seconds, duration := p.Position().Seconds(), p.Duration().Seconds()
	slider := ui.Slider(c.Key("seek"), &seconds, 0, max(.001, duration)).
		KeepFocus().Label("Position").Grow(1).Width(0).Disabled(duration <= 0)
	if slider.Changed() && duration > 0 {
		p.Seek(time.Duration(seconds * float64(time.Second)))
	}
}
```

### 11.11  A clip inside a slide

The presentation travels without a folder of companion movies. Follow the transition from a shape on a slide to a video part in the package and then to a player. The poster can still explain the scene if the screening computer cannot use its video backend.

[Read slide_video.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/slide_video.go)

```go
func (a *App) slideVideos(c *ui.Context, stage ui.Element, d *TabDoc, s *ppt.Slide, scale float32) {
	stage.Children(func() {
		for _, sh := range s.Shapes {
			if sh.VideoPart == "" {
				continue
			}
			x, y := (sh.X+sh.W/2)*scale, (sh.Y+sh.H/2)*scale
			b := ui.ButtonBase(c.Key(sh.ID)).Absolute().Left(x-18).Top(y-18).Size(36, 36).Radius(18).
				Label("Play " + path.Base(sh.VideoPart)).KeepFocus().Cursor(ui.CursorPointer).Background(ui.RGBA(14, 18, 23, .78))
			if b.Hovered() {
				b.Background(ui.RGB(38, 93, 220))
			}
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				var triangle ui.Path
				triangle.MoveTo(r.X+14, r.Y+11).LineTo(r.X+25, r.Y+18).LineTo(r.X+14, r.Y+25)
				p.FillPath(triangle.Close(), ui.RGB(255, 255, 255))
			})
			if b.Clicked() {
				a.openSlideVideo(c, d, sh.VideoPart)
			}
		}
	})
}
```

```go
func (a *App) openSlideVideo(c *ui.Context, d *TabDoc, part string) {
	// Reuse a single preview per deck so visiting several slides doesn't
	// retain the decompressed bytes of every clip.
	slot := len(a.tabs)
	for i, tab := range a.tabs {
		if v := tab.video; v != nil && v.clip != nil && v.clip.parent == d.ID {
			if v.clip.part == part && v.err == nil {
				if v.player != nil {
					v.player.Play()
				}
				a.activeIdx = i
				c.Invalidate()
				return
			}
			tab.Close()
			slot = i
			break
		}
	}
	// Read from an immutable snapshot off the UI thread. A buffered result
	// can be discarded safely if the preview closes before extraction ends.
	ready := make(chan clipResult, 1)
	pkg, svc := d.Deck.Pkg.Fork(), c.Services()
	go func() {
		data, err := pkg.ReadPartLimit(part, 64<<20)
		ready <- clipResult{data, err}
		svc.Invalidate()
	}()
	clip := &slideClip{parent: d.ID, part: part, ready: ready}
	tab := &TabDoc{ID: a.allocID(), Kind: KindVideo, Title: path.Base(part), video: &videoView{clip: clip}}
	if slot == len(a.tabs) {
		a.tabs = append(a.tabs, tab)
	} else {
		a.tabs[slot] = tab
	}
	a.activeIdx = slot
	c.Invalidate()
}
```

```go
func (v *videoView) openClip() {
	select {
	case result := <-v.clip.ready:
		v.clip.ready = nil
		v.err = result.err
		if v.err == nil {
			v.player, v.err = video.OpenData(result.data)
		}
	default:
	}
}
```

### 11.12  A title that leaves room

The width test happens before the controls appear. Read the measured title width and the space reserved on either side together. Opening the sidebar changes the budget. Moving the pointer into the bar should reveal a choice that the geometry has already made.

[Read titlebar.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/titlebar.go)

```go
func (a *App) renderTitleBar(c *ui.Context, d *TabDoc, p theme.Palette, height, left float32) {
	right := c.TitleBar().Right + 14
	a.compact = a.paneWidth-2*max(left, right) < 560
	bar := ui.Row(c).Label("Document title bar").FillWidth().Height(height).Shrink(0).
		Background(p.PaperBg).DragWindow()
	id := 0
	if d != nil {
		id = d.ID
	}
	if a.accessoryDocID != id {
		a.accessoryDocID = id
		a.titleMenuOpen, a.moreOpen, a.wordCountOpen, a.outlinePopoverOpen = false, false, false, false
	}
	bar.Children(func() {
		reveal := c.Preferences().NoHover || bar.Hovered() || bar.FocusWithin() ||
			a.titleMenuOpen || a.moreOpen || a.wordCountOpen || a.outlinePopoverOpen
		if d == nil {
			if reveal {
				a.sidebarToggle(c, p).Absolute().Right(right).Top((height - titleButton) / 2)
			}
			return
		}

		const padding = titleWing + 12
		const minName = 96
		edge := right + 2*titleButton + titleGap
		if d.Kind == KindMarkdown {
			edge += titleButton + titleGap
		}
		// Markdown has no More menu to hold a collapsed sidebar toggle.
		sidebar := d.Kind == KindMarkdown || a.paneWidth/2-edge >= padding+minName/2
		if !sidebar {
			edge -= titleButton + titleGap
		}
		center := min(a.paneWidth/2, a.paneWidth-edge-padding-minName/2)
		limit := 2 * (min(center-left, a.paneWidth-center-edge) - padding)
		name := d.filename()
		natural, _ := c.MeasureText(0, ui.Span{Text: name, Size: titleFont, Weight: 500})
		width := min(560, max(1, limit), float32(math.Ceil(float64(natural)))+1)
		room := a.paneWidth - edge - padding - center - width/2
		shortcut := room >= titleShortcutWidth+titleGap
		a.shortcut = shortcut
		a.more = d.overflow(shortcut, sidebar)
		if a.more == 0 {
			a.moreOpen = false
		}
		if shortcut {
			room -= titleShortcutWidth + titleGap
		}
		bounds := ui.Rect{X: center - width/2, W: width, H: height}
		a.titleName(c, d, p, name, bounds, room)
		if reveal {
			actions := ui.Row(c.Key("title-accessories")).Absolute().Right(right).Top(0).Bottom(0).AlignItems(ui.Center).Gap(titleGap)
			actions.Transition(ui.ElementTransition{Duration: 90 * time.Millisecond, Colors: true, Enter: &ui.Motion{}})
			actions.Children(func() {
				a.titleActions(c, d, p, shortcut, sidebar)
			})
		}
	})
}
```

```go
func (a *App) titleActions(c *ui.Context, d *TabDoc, p theme.Palette, shortcut, sidebar bool) {
	countVisible := shortcut && d.Kind == KindMarkdown && d.MDMode != mdSource
	var count ui.Element
	if countVisible {
		d.updateWordCount()
		caption := d.wordCountLabel
		if w, _ := c.MeasureText(0, ui.Span{Text: caption, Size: 11.5}); w > titleShortcutWidth-2 {
			caption = d.statValues[0]
		}
		count = accessoryText(c, p, "Word Count", caption).PaddingX(1)
		if count.Clicked() {
			a.wordCountOpen, a.outlinePopoverOpen = !a.wordCountOpen, false
		}
	} else if shortcut {
		a.titleShortcut(c, d, p)
	}

	var dots ui.Element
	if d.Kind == KindMarkdown {
		label, icon := "Reading view", iconBook
		if d.MDMode == mdReading {
			label, icon = "Edit Markdown", iconPencil
		}
		mode := chromeButton(c.Key("markdown-view"), p, label).Width(titleButton).KeepFocus()
		mode.Children(func() { sidebarIcon(c, icon, p.TextMuted) })
		if mode.Clicked() {
			a.outlinePopoverOpen, a.wordCountOpen = false, false
			d.toggleMarkdownReading()
			c.Invalidate()
		}
		dots = chromeButton(c.Key("title-outline"), p, "Outline").Width(titleButton).KeepFocus().HasPopup(ui.PopupTree)
		if dots.Clicked() {
			a.outlinePopoverOpen, a.wordCountOpen = !a.outlinePopoverOpen, false
		}
		dots.Expanded(a.outlinePopoverOpen)
	} else if a.more == 0 {
		a.sidebarToggle(c, p)
		return
	} else {
		dots = chromeButton(c.Key("title-more"), p, "More").Width(titleButton).KeepFocus()
		dots.PopoverMenuButton(func(m *ui.Menu) {
			a.moreMenu(m, d)
		}, ui.PopoverMenuButtonOptions{Open: &a.moreOpen, At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
	}
	dots.Children(func() { sidebarIcon(c, iconEllipsis, p.TextMuted) })
	if sidebar {
		a.sidebarToggle(c, p)
	}
	if !countVisible {
		count = dots
	}
	a.titlePopovers(c, d, p, count, dots)
}
```

```go
func (a *App) titleShortcut(c *ui.Context, d *TabDoc, p theme.Palette) {
	switch d.Kind {
	case KindMarkdown:
		if accessoryText(c, p, "Exit Source Code Mode ("+ui.ShortcutText(ui.Cmd, ui.KeySlash)+")", "Live").Label("Exit Source Code Mode").Clicked() {
			d.MDMode = mdLive
		}
	case KindWord, KindExcel:
		label := d.toolLabel()
		if accessoryText(c, p, label, label).Role(ui.RoleToggleButton).Checked(d.tools).Clicked() {
			d.toggleTools()
		}
	case KindPPT:
		if accessoryText(c, p, "Present", "Present").Clicked() {
			d.present()
		}
	case KindPDF:
		page, total := d.pdfPages()
		if d.canZoom() && accessoryText(c, p, "Pages", fmt.Sprintf("%d / %d", page, total)).Role(ui.RoleToggleButton).Checked(a.showSidebar && a.outlineOpen).Clicked() {
			a.togglePages()
		}
	case KindImage:
		if v := d.picture; v != nil && v.src != nil {
			label := fitWindow
			if v.fit {
				label = actualPixels
			}
			if accessoryText(c, p, label, fmt.Sprintf("%.0f%%", v.zoom*v.screenScale*100)).Clicked() {
				if v.fit {
					v.zoomKey(ui.Key0)
				} else {
					v.fitWindow()
				}
			}
		}
	}
}
```

### 11.13  The second home of Format

Start with a wide Word window. Trace the boolean for a visible shortcut into the set of menu entries. Narrow the window until the shortcut disappears. The same test now allows Format in the menu. This is why the data ledger stores a route alongside the action.

[Read controls.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/controls.go)

```go
func (d *TabDoc) overflow(shortcut, sidebar bool) moreActions {
	var actions moreActions
	if !sidebar {
		actions |= moreSidebar
	}
	switch d.Kind {
	case KindWord, KindExcel:
		if d.Kind == KindWord {
			actions |= moreCount
		}
		if !shortcut {
			actions |= moreTools
		}
		if d.hasOutline() {
			actions |= moreNavigation
		}
	case KindPPT:
		actions |= moreSlides
		if !shortcut {
			actions |= morePresent
		}
	case KindPDF, KindImage:
		if d.canZoom() {
			actions |= moreZoom
			if d.Kind == KindPDF && !shortcut {
				actions |= morePages
			}
		}
	}
	return actions
}
```

```go
func (d *TabDoc) toolLabel() string {
	if d.delimited() {
		return "Table"
	}
	return "Format"
}
```

```go
func (d *TabDoc) toggleTools() {
	d.tools = !d.tools
	d.picker = ""
}
```

```go
func (a *App) moreMenu(m *ui.Menu, d *TabDoc) {
	items := a.more
	if items&moreCount != 0 && m.Item("Word Count").Chosen() {
		a.wordCountOpen = true
	}
	if items&moreTools != 0 && m.Item(d.toolLabel()).Checked(d.tools).Chosen() {
		d.toggleTools()
	}
	if items&moreNavigation != 0 {
		if items&(moreCount|moreTools) != 0 {
			m.Separator()
		}
		a.navigationItem(m)
	}
	if items&morePresent != 0 && m.Item("Present").Chosen() {
		d.present()
	}
	if items&moreSlides != 0 {
		a.slideMenuItem(m, d)
		if !(a.showSidebar && a.outlineOpen) && m.Item("Pin Slides to Sidebar").Chosen() {
			a.showOutlineSidebar()
		}
		m.Separator()
		if m.Item("Insert").Checked(d.tools).Chosen() {
			d.toggleTools()
		}
		if m.Item("New Slide").Chosen() {
			d.addSlide()
		}
	}
	if items&morePages != 0 && m.Item("Pages").Checked(a.showSidebar && a.outlineOpen).Chosen() {
		a.togglePages()
	}
	if items&moreZoom != 0 {
		if d.Kind == KindPDF {
			a.zoomMenu(m, actualSize, fitWidth)
			if a.Win != nil && d.canFindPDF() && m.Item("Find…").Shortcut(ui.Cmd, ui.KeyF).Chosen() {
				a.PDFFind()
			}
		} else {
			a.zoomMenu(m, actualPixels, fitWindow)
			if m.Item(gridLabel).Checked(d.picture.grid).Chosen() {
				d.picture.grid = !d.picture.grid
			}
		}
	}
	if items&moreSidebar != 0 && m.Item("Toggle Sidebar").Checked(a.showSidebar).Shortcut(ui.Cmd|ui.Shift, ui.KeyL).Chosen() {
		a.ToggleSidebar()
	}
}
```

### 11.14  Paginating the print feature

The text editor has already measured the paragraphs when pagination starts. A large picture needs room and can move to the next page. The interesting part of this pass is the difference between a gap inserted for display and a character typed into the document.

[Read word_pages.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/word_pages.go)

```go
func (p *wordPagination) paginate(boxes []richtext.ParagraphBox) bool {
	sheet := p.paper
	heights := []float32{sheet.Height}
	gaps := make([]float32, len(boxes))
	var origin, delta float32
	for i, b := range boxes {
		if i < len(p.gaps) {
			delta -= p.gaps[i]
		}
		top := b.Top + delta
		if i > 0 && top+b.Height > origin+sheet.Height-sheet.Top-sheet.Bottom {
			origin += heights[len(heights)-1] + pageGap
			heights = append(heights, sheet.Height)
			gaps[i] = max(0, origin-top)
			if i < len(p.gaps) && gaps[i]-p.gaps[i] < .05 && p.gaps[i]-gaps[i] < .05 {
				gaps[i] = p.gaps[i]
			}
			top += gaps[i]
			delta += gaps[i]
		}
		heights[len(heights)-1] = max(sheet.Height, heights[len(heights)-1], top-origin+b.Height+sheet.Top+sheet.Bottom)
	}
	changed := !slices.Equal(gaps, p.gaps) || !slices.Equal(heights, p.heights)
	p.gaps, p.heights = gaps, heights
	return changed
}
```

### 11.15  Selecting a block of cells

Drag a selection in both directions and compare the resulting rectangle. The anchor can be at either corner. Look for the code that handles the larger merged labels on the first sheet before the next edit reaches the workbook.

[Read view_excel.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/view_excel.go)

```go
func (d *TabDoc) selection() excel.MergeRange {
	return excel.MergeRange{R1: min(d.SelRow, d.SelAnchorRow), C1: min(d.SelCol, d.SelAnchorCol), R2: max(d.SelRow, d.SelAnchorRow), C2: max(d.SelCol, d.SelAnchorCol)}
}
```

```go
func (d *TabDoc) selectCell(r, c int, extend bool) {
	d.SelRow = max(0, min(r, excel.MaxRows-1))
	d.SelCol = max(0, min(c, excel.MaxCols-1))
	if !extend {
		if m, ok := d.Workbook.FindMerge(d.SheetIdx, d.SelRow, d.SelCol); ok {
			d.SelRow, d.SelCol = m.R1, m.C1
		}
		d.SelAnchorRow, d.SelAnchorCol = d.SelRow, d.SelCol
	}
}
```

```go
func (d *TabDoc) xlEdit(fn func()) {
	d.finishCell(true)
	d.xl.history.Push(d.Workbook)
	fn()
	d.xlChanged()
}
```

```go
func (d *TabDoc) finishCell(commit bool) {
	if !d.EditingCell {
		return
	}
	d.EditingCell, d.xl.inline = false, false
	if commit && d.CellInput != d.Workbook.GetInputText(d.SheetIdx, d.SelRow, d.SelCol) {
		d.xl.history.Push(d.Workbook)
		d.Workbook.SetRaw(d.SheetIdx, d.SelRow, d.SelCol, d.CellInput)
		d.xlChanged()
	}
}
```

### 11.16  The last pixel of paper

Toggle the page list on the technical paper and watch the new width. The page containing the title should remain recognizable. A group of pages with different dimensions also needs a consistent coordinate system for scrolling.

[Read view_pdf.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/view_pdf.go)

```go
func (a *App) renderPDFView(c *ui.Context, doc *TabDoc, pal theme.Palette) {
	useNative := doc.PDFNative != nil && a.Win != nil
	if !useNative && !fallbackPDFHasDoc(doc) {
		return
	}

	isLocked := false
	if useNative {
		isLocked = doc.PDFNative.locked
	} else {
		isLocked = fallbackPDFLocked(doc)
	}

	if isLocked {
		a.pdfHost.detach()
		ui.Column(c).Grow(1).FillWidth().Center().Gap(12).Background(pal.DeskBg).Children(func() {
			ui.Text(c, "This PDF is password protected").FontSize(16).Bold().TextColor(pal.Text)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				inp := ui.TextInput(c.Key("pdf-pass"), &doc.PDFPass).Password().Placeholder("Enter password").Width(240).AutoFocus()
				if inp.Submitted() || ui.PrimaryButton(c, "Unlock").Clicked() {
					var ok bool
					if useNative {
						ok = doc.PDFNative.Unlock(doc.PDFPass)
					} else {
						ok = fallbackPDFUnlock(doc, doc.PDFPass)
					}
					if !ok {
						c.Toast("Incorrect PDF password")
					}
					doc.PDFPass = ""
				}
			})
		})
		return
	}

	if useNative {
		if !a.pdfHost.attach(doc.ID, doc.PDFNative, a.refreshWindow) {
			return
		}
		if doc.PDFFindQuery != doc.PDFNative.searchApplied {
			a.pdfHost.startSearch(doc.PDFNative, doc.PDFFindQuery)
		}
	}

	ui.Column(c).Grow(1).FillWidth().Background(pal.DeskBg).Children(func() {
		if useNative {
			a.renderNativePDFView(c)
		} else {
			a.renderPDFBitmapCanvas(c, doc, pal)
		}
		findFocused := false
		if useNative && doc.findOpen {
			floatingFind(c, pal).Children(func() {
				inp := ui.TextInput(c.Key("pdf-find"), &doc.PDFFindQuery).
					Label("Find in PDF").Search().Placeholder("Search…").Grow(1).Width(0)
				if doc.PDFFindFocus {
					inp.Focus()
					doc.PDFFindFocus = false
				}
				findFocused = inp.Focused()
				if inp.Submitted() && c.Modifiers()&ui.Shift != 0 {
					a.pdfHost.stepMatch(doc.PDFNative, -1)
				} else if inp.Submitted() {
					a.pdfHost.stepMatch(doc.PDFNative, 1)
				}

				if doc.PDFFindQuery != "" {
					cnt := doc.PDFNative.matchCount()
					status := "0 / 0"
					if cnt > 0 {
						status = fmt.Sprintf("%d / %d", doc.PDFNative.matchIdx+1, cnt)
					} else if doc.PDFNative.searching {
						status = "…"
					}
					ui.Text(c, status).FontSize(11.5).TextColor(pal.TextMuted)
					if quiet(c, pal, "Previous match", "↑", false).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, -1)
					}
					if quiet(c, pal, "Next match", "↓", false).Disabled(cnt == 0).Clicked() {
						a.pdfHost.stepMatch(doc.PDFNative, 1)
					}
				}
				if quiet(c, pal, "Close search", "×", false).Clicked() || c.Shortcut(0, ui.KeyEscape) {
					doc.findOpen = false
					doc.PDFFindQuery = ""
					a.pdfHost.clearSearch(doc.PDFNative)
					a.pdfHost.focusPDF(a.Win)
				}

			})
		}

		// Keyboard shortcuts when the MyGo surface has focus (headless tests, search bar, non-macOS).
		if !a.palette.Open {
			if useNative && c.Shortcut(ui.Cmd, ui.KeyF) {
				a.PDFFind()
			} else if useNative && c.Shortcut(ui.Cmd|ui.Shift, ui.KeyG) {
				a.StepPDFFind(-1)
			} else if useNative && c.Shortcut(ui.Cmd, ui.KeyG) {
				a.StepPDFFind(1)
			} else if !findFocused {
				for _, key := range [...]ui.Key{ui.KeyEqual, ui.KeyMinus, ui.Key0, ui.Key9} {
					if c.Shortcut(ui.Cmd, key) {
						a.Zoom(key)
						break
					}
				}
			}
		}

	})
}
```

```go
func (d *TabDoc) pdfPages() (page, total int) {
	if d.PDFNative != nil {
		return d.PDFNative.savedPage + 1, d.PDFNative.pageCount
	}
	return d.PDFCurPage + 1, fallbackPDFPageCount(d)
}
```

```go
func (a *App) togglePages() {
	a.showSidebar = !(a.showSidebar && a.outlineOpen)
	a.outlineOpen = a.showSidebar
	a.searchOpen = false
	a.fileFilter = ""
}
```

### 11.17  An editor with many languages

Open Explore.py and Media.json in turn. One uses Python functions and the other a sequence of objects. A name and an initial line give the editor evidence about which grammar to use. A plain-text file can still be useful when that evidence is absent.

[Read code_mode.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/code_mode.go)

```go
func codeLanguage(filename, text string) *editor.Language {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jsonl", ".ndjson":
		return editor.LanguageNamed("JSON")
	}
	return editor.LanguageForText(filename, text)
}
```

```go
func (d *TabDoc) setLanguage(lang *editor.Language) {
	d.CodeLang = plainText
	if lang != nil {
		d.CodeLang = lang.Name
	}
	d.headings = nil
	if d.Editor != nil {
		d.Editor.Buffer.SetLanguage(lang)
		d.Editor.NoIndentGuides = lang == nil
	} else {
		d.largeSyntax = highlight.LangPlain
		if lang != nil && len(lang.Extensions) > 0 {
			d.largeSyntax = highlight.Detect(lang.Extensions[0])
		}
	}
}
```

```go
func (d *TabDoc) detectLanguage() {
	// A shebang only needs a short prefix, even for a multi-megabyte first line.
	var prefix string
	if d.Editor != nil {
		b := d.Editor.Buffer
		prefix = b.Slice(0, min(512, b.Len()))
	} else if d.LargeText != nil {
		prefix = d.LargeText.PreviewLine(0, 512)
	}
	d.setLanguage(codeLanguage(d.filename(), prefix))
}
```

### 11.18  Leaving the workspace

A count of words is a small piece of derived state. A picture cache or a movie player can hold far more. Read the closing path at the end of the tour and identify what remains independent in the other open tabs.

[Read doc.go](https://github.com/lgqfhwy/silkpane/blob/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04/internal/ui/shell/doc.go)

```go
func (d *TabDoc) releaseImages() {
	if d.mdImages != nil {
		d.mdImages.close()
		d.mdImages = nil
		// Block content closures reference the document image cache.
		d.Editor.SetBlocks(nil)
	}
	if d.picture != nil {
		d.picture.release()
	}
}
```

```go
func (d *TabDoc) Close() {
	if d.video != nil {
		d.video.close()
		d.video = nil
	}
	d.releaseImages()
	d.picture = nil
	if d.LargeText != nil {
		_ = d.LargeText.Close()
		d.LargeText = nil
	}
	if d.PDFNative != nil {
		d.PDFNative.Close()
		d.PDFNative = nil
	}
	closeFallbackPDF(d)
}
```

```go
func (d *TabDoc) updateWordCount() {
	var version uint64
	switch {
	case d.Editor != nil:
		version = d.Editor.Buffer.Version()
	case d.WordRT != nil:
		version = d.WordRT.Version()
	}
	if d.wordCountLabel != "" && d.statsVersion == version {
		return
	}
	var s mdeng.Stats
	switch {
	case d.Editor != nil:
		s = mdeng.ComputeStats(d.Editor.Buffer.String())
	case d.WordRT != nil:
		s = mdeng.ComputeStats(d.WordRT.Text().PlainText())
	default:
		s = mdeng.ComputeStats(d.WordDoc.Text.PlainText())
	}
	d.statsVersion = version
	d.statValues = [4]string{formatCount(s.Words), formatCount(s.Chars), formatCount(s.Lines), "~" + formatCount((s.Words+199)/200) + " min"}
	d.wordCountLabel = d.statValues[0] + " Words"
	if s.Words == 1 {
		d.wordCountLabel = "1 Word"
	}
}
```

## 12. Location index and permissions

The screen credits live with the project so a change of machine will keep the spelling, punctuation and original links. Each name below matches a file stem in the image or film folder. The comparisons refer to the supplied copies. Keep a record of changes whenever you edit them.

### Paranal

[The VLT and the radiant Milky Way](https://www.eso.org/public/images/D5C1091-CC/) · G. Hüdepohl (atacamaphoto.com)/ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Use this diagonal skyline to compare a full photograph with the smaller picture in the text.

`Images/Paranal.jpg` · 4,000 × 2,670 · 2.84 MB

### Ridge

[Paranal beneath the Milky Way](https://www.eso.org/public/images/colosimo-130704-004/) · John Colosimo (colosimophotography.com)/ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Compare the dark ground with the more distant view in Paranal. Look for the first visible point of light on the ridge.

`Images/Ridge.jpg` · 4,000 × 2,667 · 7.79 MB

### Horizon

[The Milky Way Shines on Paranal](https://www.eso.org/public/images/epod-cc-rf18284/) · B. Fugate (FASORtronics)/ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Keep this alternate horizon available when the foreground in the opening picture feels too prominent.

`Images/Horizon.jpg` · 4,000 × 2,662 · 2.37 MB

### Observatory

[A Dark Sky Full of Light](https://www.eso.org/public/images/horalek-vst-milky-way/) · P. Horálek/ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

The almost square frame is a useful test of the change from a full-width preview to a portrait page.

`Images/Observatory.jpg` · 4,000 × 3,966 · 5.96 MB

### Lagoon

[VISTA’s infrared view of the Lagoon Nebula (Messier 8)](https://www.eso.org/public/images/eso1101d/) · ESO/VVV. Acknowledgment: Cambridge Astronomical Survey Unit · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Follow the line of dark dust across the field. Do not confuse the astronomical subject with the lake in the opening chapter.

`Images/Lagoon.jpg` · 4,000 × 2,202 · 8.08 MB

### Carina

[The Carina Nebula in infrared light](https://www.eso.org/public/images/eso1828a/) · ESO/J. Emerson/M. Irwin/J. Lewis · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

The portrait format offers a counterpoint to the horizontal panorama. Inspect the fine structure on a large display.

`Images/Carina.jpg` · 3,744 × 4,000 · 12.04 MB

### Twilight

[Distant time-lapse of Paranal](https://www.eso.org/public/videos/uhd_bt_paranal_01/) · ESO/B. Tafreshi · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

This brief transition includes a black coded tail. Check the chosen out point against the actual player.

`Films/Twilight.mp4` · 3,840 × 2,160 · 8.08 seconds · 55.26 MB

### Nightfall

[Night sky revealed over Paranal](https://www.eso.org/public/videos/uhd_bt_paranal_03/) · ESO/B.Tafreshi · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Make this the middle of the three-shot study. The low variation in average gray level is part of the story.

`Films/Nightfall.mp4` · 3,840 × 2,160 · 18.44 seconds · 119.43 MB

### LaSilla

[Milky Way moves over the NTT](https://www.eso.org/public/videos/bt_lasilla2_ntt/) · ESO/B. Tafreshi (twanight.org) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

The final scene keeps a human structure under the moving sky. Spell out La Silla on the screen.

`Films/LaSilla.mp4` · 3,840 × 2,160 · 20.00 seconds · 82.42 MB

### Volcanoes

[Snowy Licancabur and Jurique](https://www.eso.org/public/images/alma_shiftchange/) · ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

The vehicle below the peaks supplies scale. The title on the source page gives both names.

`Images/Volcanoes.jpg` · 4,000 × 2,657 · 4.56 MB

### Miscanti

[Panorama of a beautiful habitat in the desert](https://www.eso.org/public/images/z4a5510-editar-cc/) · A. Duro/ESO · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Use the whole sweep when introducing the Chilean landscape. Preserve the space at both ends of the water.

`Images/Miscanti.jpg` · 4,000 × 1,039 · 1.80 MB

### Sunset

[Sunset at Paranal Observatory](https://www.eso.org/public/videos/pao-sunsetclouds/) · ESO/B. Tafreshi · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

The screening edition embeds a smaller silent copy of this original. Compare the red horizon with the blue hour at Miscanti.

`Films/Sunset.mp4` · 3,840 × 2,160 · 10.64 seconds · 42.21 MB

### Cloudscape

[Time-lapse of unique cloudscape over La Silla](https://www.eso.org/public/videos/uhd_cm_lasilla_01/) · ESO/C.Malin · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

Begin with the sun beside the tower. Play through the change of sky before selecting an excerpt.

`Films/Cloudscape.mp4` · 3,840 × 2,160 · 60.96 seconds · 231.25 MB

### Colorado

[River Detail: Colorful Reflections](https://www.nps.gov/media/video/view.htm?id=E914CCBB-155D-451F-67145502215368AD) · NPS Video:Blum, Well, and Wang · Public domain (NPS)

Use a short passage between two broader views. The ripples turn the rock wall into a moving surface.

`Films/Colorado.mp4` · 1,920 × 1,080 · 41.17 seconds · 32.25 MB

### NorthRim

[North Rim Summer Timelapse - B-roll Video](https://www.nps.gov/media/video/view.htm?id=A0B31272-155D-451F-6789248D8761783B) · NPS Video: Blum, Wells, and Wang · Public domain (NPS)

Consider the sequence around the middle of this longer reel when a demonstration needs several timeline jumps.

`Films/NorthRim.mp4` · 1,920 × 1,080 · 102.42 seconds · 27.74 MB

### Moraine

[Moraine Lake](https://commons.wikimedia.org/wiki/File:Moraine_Lake.jpg) · Mike Boehmer · [CC BY 2.0](https://creativecommons.org/licenses/by/2.0/)

This is the opening plate. Carry the source and attribution into any recording that includes the reading view.

`Images/Moraine.jpg` · 4,000 × 2,775 · 9.95 MB

---

**Night Shift** · The Silkpane field guide

The implementation passages above are from [Silkpane, revision c8f9de5](https://github.com/lgqfhwy/silkpane/tree/c8f9de5f09ecad99587d9ae0c88f85b7860a2e04). The media licenses apply to the individual works identified in the location index. See [ESO's credit guidance](https://www.eso.org/public/copyright/) and the individual National Park Service records for details.

The last frame belongs to the people who made the pictures. Leave their names up long enough to read them.
