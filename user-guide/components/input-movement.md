# InputMovement

Moves the object while the keys you choose are held. This is what turns an object into something the player steers.

## Attributes

![The InputMovement card, with both axes on and their keys set](../images/card-input-movement.png)

| Attribute | Description |
| --- | --- |
| **Speed** | Movement speed |
| **Horizontal** | Enables or disables horizontal movement. |
| **Horizontal Keys** | Keys used to move left and right. |
| **Vertical** | Enables or disables vertical movement. |
| **Vertical Keys** | Keys used to move up and down. |

> `Speed` is in world units per second. Each axis has a tick box that turns it on, and its two key pickers only appear once it is on.

## Configuring it

Enable the axes you want to use and assign keys to each one. **The default keys are A/D for horizontal movement and W/S for vertical movement.**
- Disabling an axis clears its assigned keys.
- Leave an axis disabled to restrict movement to one direction. For example, a paddle can use horizontal movement only.
- Negative Speed values reverse the movement directions.

## Requirements

- **Required:** [`Transform`](./transform.md). Required to change the object's position.

## In practice

### A character you steer in any direction

Enable both axes and set Speed to around 200. The default keys provide movement in all directions.

### A paddle

Enable horizontal movement and disable vertical movement to restrict the paddle to a single axis.