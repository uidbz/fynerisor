# fynerisor F18 evidence: shared canvas-object surface

Canvas-object types analyzed: **58** (types carrying the Show/Hide/Refresh trio; other registered types such as scene handles and db rows are excluded).

## Methods present on every canvas type (safe interface core)

| method | identical signature across all? | distinct signatures |
|---|---|---|
| Hide | yes | 1 |
| Refresh | yes | 1 |
| Show | yes | 1 |

## Signature divergences on common methods

(none — every common method has one printed signature)

## Coverage layers (candidate interface stack)

Methods ranked by how many canvas types carry them. A layer with a high, uniform count and one printed signature is a good interface; low or mixed counts mean the method belongs on a narrower type.

| method | types / 58 | distinct signatures |
|---|---|---|
| Hide | 58/58 | 1 |
| Refresh | 58/58 | 1 |
| Show | 58/58 | 1 |
| Resize | 56/58 | 1 |
| Move | 53/58 | 1 |
| MinSize | 51/58 | 1 |
| Visible | 51/58 | 1 |
| Append | 14/58 ⚠ | 2 |
| Remove | 10/58 ⚠ | 2 |
| Text | 9/58 | 1 |
| SetText | 8/58 ⚠ | 2 |
| SetTitle | 6/58 ⚠ | 2 |
| OnHover | 5/58 | 1 |
| OnSecondaryTap | 5/58 | 1 |
| OnSelected | 5/58 | 1 |
| OnTap | 5/58 | 1 |
| ResetZoom | 5/58 | 1 |
| SetDismissText | 5/58 | 1 |
| SetZoomEnabled | 5/58 | 1 |
| ShowGrid | 5/58 | 1 |
| ShowValues | 5/58 | 1 |
| WriteSVG | 5/58 | 1 |
| OnChanged | 4/58 | 1 |
| Select | 4/58 | 1 |
| Selected | 4/58 ⚠ | 2 |
| SetColor | 4/58 ⚠ | 2 |
| AddHLine | 3/58 ⚠ | 2 |
| Disable | 3/58 | 1 |
| Enable | 3/58 | 1 |
| SetSelected | 3/58 | 1 |
| Truncation | 3/58 | 1 |
| Unselect | 3/58 | 1 |
| Wrapping | 3/58 | 1 |
| AddSeries | 2/58 | 1 |
| ClearSeries | 2/58 | 1 |
| CreateItem | 2/58 | 1 |
| Disabled | 2/58 | 1 |
| Importance | 2/58 | 1 |
| Length | 2/58 | 1 |
| Max | 2/58 | 1 |
| Min | 2/58 | 1 |
| OnTapped | 2/58 ⚠ | 2 |
| OnUnselected | 2/58 | 1 |
| PlaceHolder | 2/58 | 1 |
| RemoveIndex | 2/58 | 1 |
| RowCount | 2/58 ⚠ | 2 |
| SelectedIndex | 2/58 ⚠ | 2 |
| SeriesCount | 2/58 | 1 |
| SetConfirmText | 2/58 | 1 |
| SetContent | 2/58 | 1 |
| SetData | 2/58 | 1 |
| SetImageFromURI | 2/58 | 1 |
| SetOptions | 2/58 | 1 |
| SetPoints | 2/58 | 1 |
| SetSeriesColor | 2/58 | 1 |
| SetSeriesLineWidth | 2/58 | 1 |
| SetValues | 2/58 | 1 |
| ShowAtPosition | 2/58 | 1 |
| Start | 2/58 | 1 |
| Stop | 2/58 | 1 |
| UnselectAll | 2/58 | 1 |
| UpdateItem | 2/58 | 1 |
| Value | 2/58 | 1 |

## Divergent signatures among widely-shared methods

For methods carried by at least 46/58 types: none diverge.


## Container verbs (candidate Container interface)

- Append: 14/58 canvas types
- Remove: 10/58 canvas types

## Read: is one CanvasObject interface enough?

- The intersection above is the method set a single `CanvasObject` interface could carry without any implementation diverging.
- Common methods with >1 printed signature need a shared signature (or a rename) before they can sit on one interface under F18's lookup rule.
- Methods absent from some types (Append/Remove, bespoke getters) belong on a sub-interface (e.g. Container), not the root.
