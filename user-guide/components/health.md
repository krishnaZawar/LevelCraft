# Health

Stores an object's health.

## Attributes

![The Health card, showing a health value of 100](../images/card-health.png)

| Attribute | Description |
| --- | --- |
| **Health** | Starting amount of health. |

## Configuring it

Set the starting health value for the object.

Health decreases during gameplay as the object takes damage. When it reaches zero or below, the object is destroyed.

Health changes during gameplay are temporary. When the game is stopped and started again, the object returns to its configured starting value.

## In practice

### A player that can take damage

Add `Health` to the player and set its starting value to 100.

When the player takes damage during gameplay, its health decreases. The component keeps track of the remaining health throughout the run.
