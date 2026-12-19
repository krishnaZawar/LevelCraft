# Color

What the object is drawn in. Without it an object still exists and still collides, it is just not something you can see.

## Attributes

![The Color card, with R, G, B and A sliders](../images/card-color.png)

`R`, `G` and `B` are colour channels from 0 to 255. `A` is opacity, from 0 invisible to 255 solid. A new `Color` starts black and fully opaque.

## Configuring it

Drag the sliders, or type a number next to one. Values outside 0 to 255 are clamped rather than rejected, so `900` becomes `255`.

Lowering `A` is useful while building, for example to see an object sitting behind another one.

## Requirements

- **Required:** `Transform`. A colour with no position and no size has nowhere to be drawn, so the object is skipped entirely.
- **Optional:** none.

## In practice

Colour is how you tell objects apart while building, so it is worth using deliberately.

| Object | A colour that reads well |
| --- | --- |
| Player | Something bright and unmistakable |
| Enemy | Red, because players already expect it |
| Wall | Grey and flat, so it stays in the background |
| Coin | Yellow, and distinct from the player |

---

Back to [all components](./README.md).
