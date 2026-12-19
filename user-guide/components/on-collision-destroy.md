# OnCollisionDestroy

Destroys the objects this one touches, chosen by group. This is how a coin disappears when it is collected, or a bullet removes what it hits.

## Attributes

![The OnCollisionDestroy card, with one group row set to coins](../images/card-on-collision-destroy.png)

A list of groups. Every object in a listed group is destroyed on contact.

## Configuring it

**Add group** picks from the groups your scene already uses, and the cross removes one. List as many as you need.

The rule destroys **the other** object, not the one carrying it. This is the part worth pausing on:

> A player carrying `OnCollisionDestroy` set to `coins` **collects** coins. A coin carrying it set to `player` **deletes the player**.

So put the component on whichever object should survive the contact.

## Requirements

- **Required:** `Collider` on **this object and on the target**. Without colliders there is no collision, and the rule never fires.
- **Optional:** none.

## In practice

**Collectible coins**

| Object | Group | Carries |
| --- | --- | --- |
| Player | `player` | `OnCollisionDestroy` set to `coins` |
| Coin | `coins` | `Collider` |

Every coin in the group disappears on contact, including ones you add later. That is the advantage of naming a group rather than an object.

**A bullet that vanishes on impact**

The bullet should be destroyed, so the rule goes on the thing it hits, targeting the `bullets` group.

> A rule pointing at a group no object uses never fires, and nothing warns you. Check the spelling of the group name first when nothing happens.

---

Back to [all components](./README.md).
