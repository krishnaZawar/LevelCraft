# Color

Controls the colour and opacity of a GameObject.

## Attributes

![The Color card, with R, G, B and A sliders](../images/card-color.png)

| Attribute | Description |
| --- | --- |
| **R** | Red channel (0–255). |
| **G** | Green channel (0–255). |
| **B** | Blue channel (0–255). |
| **A** | Opacity (0 = transparent, 255 = fully opaque). |

## Configuring it

Adjust the sliders or enter values directly. Values outside the 0–255 range are clamped automatically.

Lower the alpha (A) value to make an object transparent, which can help when working with overlapping objects.

## Requirements

- **Required:** [`Transform`](./transform.md). Objects without a Transform are not drawn.