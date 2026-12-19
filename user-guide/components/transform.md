# Transform

Where the object is and how big it is. This is the component almost everything else is built on.

An object without a `Transform` has no position, so **nothing draws it and nothing can move it**. It exists in the hierarchy and is invisible on the canvas.

## Attributes

![The Transform card, showing X, Y, W and H](../images/card-transform.png)

`X` and `Y` place the **top left corner** of the object, not its centre. `W` and `H` are its width and height. Each starts at `100`.

## Configuring it

Drag an object on the canvas to set `X` and `Y`, and drag its handles to set `W` and `H`. The numbers on the card follow along as you work.

Type the values directly when you want something exact, such as a wall that lines up precisely with another.

## Requirements

- **Required:** none.
- **Optional:** none. `Transform` stands on its own.

## In practice

Every visible object in your game has one. If an object is missing from the canvas, a missing `Transform` is almost always why.

| Object | Why the size matters |
| --- | --- |
| Player | Small enough to fit through the gaps you leave |
| Wall | Long and thin, so it reads as a wall |
| Coin | Small, so collecting it needs some aim |

---

Back to [all components](./README.md).
