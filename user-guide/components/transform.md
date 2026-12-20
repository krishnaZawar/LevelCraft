# Transform

The Transform component defines an object's position and size in the scene.

It is required by most components that deal with an object's appearance, movement, or collisions. Without a Transform, an object has no position or size, so it won't appear on the canvas.

## Attributes

![The Transform card, showing X, Y, W and H](../images/card-transform.png)

| Attribute | Description |
| --- | --- |
| **X** | Horizontal position of the object's top-left corner. |
| **Y** | Vertical position of the object's top-left corner. |
| **W** | Width of the object. |
| **H** | Height of the object. |

## Configuring the Transform

You can change the Transform directly on the canvas or through the Attributes panel.
- **Move**: Drag the object on the canvas to change its X and Y values.
- **Resize**: Drag the object's handles to change its W and H values.
- **Set exact values**: Enter the numbers directly in the Attributes panel.

Changes made on the canvas are reflected in the component card, and vice versa.
