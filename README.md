# casingworks

Planning and record keeping for a commercial mushroom farm: compost and substrate, the
growing rooms and their air, the crop cycle from filling to the last flush, picking and
the cold store.

The work is in Go with the standard library only. Quantities are read with their units,
so a missing or wrong unit is caught at the door.

## Building

```
go build ./cmd/casingworks
go test ./...
```
