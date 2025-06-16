# casingworks

Planning and record keeping for a commercial mushroom farm: compost and substrate, the
growing rooms and their air, the crop cycle from filling to the last flush, picking and
the cold store, disease and hygiene, and a record of every fill and what it gave.

It is one command line program in Go, built on the standard library alone. Quantities
are read with their units, so a missing or wrong unit is caught at the door, and every
result can be written in metric or US units.

## Building

```
go build ./cmd/casingworks
go test ./...
```

## What it does

| group | commands |
|---|---|
| the crop | `species`, `spawn`, `cycle`, `schedule`, `forecast`, `water`, `yield` |
| compost and substrate | `compost`, `supplement`, `pasteur`, `casing`, `blocks`, `sterilise`, `spent` |
| rooms and air | `room`, `air`, `ventilate`, `duct`, `cooling`, `humidify`, `log` |
| picking and the cold store | `grade`, `pickers`, `crew`, `chill`, `shelf`, `dry`, `orders`, `trace` |
| disease and hygiene | `disease`, `risk`, `pests`, `cookout`, `steam`, `dilute` |
| the farm record | `new`, `record`, `info`, `lint`, `yields`, `compare`, `board`, `cost`, `report`, `schema` |
| help | `explain`, `completion` |

`casingworks help <command>` shows a command's options and an example, and
`casingworks explain` lists the words of the trade it uses.

## A few examples

How a crop is doing two flushes in, and where it is heading:

```
$ casingworks yield --species white --substrate 32t --picked 4600kg,3100kg --area 336m2
  measure         so far      whole crop
  crop            7700 kg     9240 kg
  efficiency      75.2%       90.2%
  a tonne         241 kg/t    289 kg/t
  a square metre  22.9 kg/m2  27.5 kg/m2

2 flushes of 3 in; the whole crop is projected from White button's usual flush shares.
White button usually gives 75% to 100%.
```

What it takes to bring the busiest day's pick down to store temperature, three ways:

```
$ casingworks chill --species white --crop 1616kg
  method  time     heat out  respired  peak load  water lost
  room    505 min  29.1 kWh  2.8 kWh   7.88 kW    3.8 kg (0.24%)
  forced  152 min  27.1 kWh  0.8 kWh   24.39 kW   3.8 kg (0.24%)
  vacuum  25 min   26.4 kWh  0.2 kWh   63.40 kW   38.3 kg (2.37%)

1616 kg of White button from 18.0 C to 3.0 C, on air at 0.5 C.
White button respires 167 mg of carbon dioxide a kilogram an hour picked, and 38 at the target.
Within 4.0 hours: forced, vacuum.
```

A room's pick sheet summed by grade, with the lower grades held to a share:

```
$ casingworks grade examples/room4-picks.csv --seconds "open cup,flat" --share 25%
  grade             flush 1  flush 2  flush 3  all      share
  closed cup        2838 kg  1919 kg  930 kg   5687 kg  61.6%
  open cup (lower)  1001 kg  689 kg   324 kg   2013 kg  21.8%
  button            455 kg   309 kg   158 kg   923 kg   10.0%
  flat (lower)      273 kg   180 kg   158 kg   610 kg   6.6%
  all               4567 kg  3096 kg  1571 kg  9234 kg  100%

240 picks on 4 grades.
The lower grades took 28.4% of the crop.
Check: the lower grades took 28.4% of the crop, over the 25% allowed.
```

The farm record summed up room by room:

```
$ casingworks info examples/hollow-lane.json
  room  beds    fills  picked  efficiency  now
  1     336 m2  3      22.6 t  87.6%       white, day 36
  2     336 m2  3      23.6 t  92.3%       white, day 29
  3     336 m2  3      18.3 t  89.3%       white, day 22
  4     336 m2  3      17.2 t  83.9%       white, day 15
  5     336 m2  3      17.8 t  87.1%       white, day 8
  6     336 m2  3      17.8 t  86.8%       brown, day 1

Hollow Lane: 6 rooms and 18 fills, 117.3 t picked.
Efficiency is over the crops emptied; now is as of 2025-05-19.
```

How full each room has been kept since March, and how long it stood between crops:

```
$ casingworks board --from 2025-03-01 examples/hollow-lane.json
  room  crops  days full  days empty  occupied  longest turnaround
  1     2      75         4           94.9%     4 days
  2     2      73         6           92.4%     4 days
  3     3      71         8           89.9%     4 days
  4     3      71         8           89.9%     4 days
  5     3      71         8           89.9%     4 days
  6     2      71         8           89.9%     4 days

From 2025-03-01 to 2025-05-19 the rooms held a crop 91.1% of the time.
```

A room's picks sent out against three customers' standing orders, a lower grade made up
from the next better one:

```
$ casingworks orders examples/room4-picks.csv examples/room4-orders.csv --upgrade --by customer
  customer     ordered  sent     upgraded  short    filled
  Wholesale    5850 kg  4609 kg  0 kg      1241 kg  78.8%
  Market       3650 kg  3003 kg  43 kg     647 kg   82.3%
  Greengrocer  1700 kg  1411 kg  0 kg      289 kg   83.0%

9234 kg picked against 11200 kg ordered: 9023 kg sent, 80.6% of the orders.
43 kg went out as a lower grade than it was picked.
210 kg was past keeping 1 day before it could be sent.
Check: Wholesale went short of 1241 kg, 21.2% of what it ordered.
Check: Market went short of 647 kg, 17.7% of what it ordered.
Check: Greengrocer went short of 289 kg, 17.0% of what it ordered.
```

## Output and exit codes

Results come as a lined-up table with notes under it. `--csv` writes the table alone,
`--markdown` the table and notes as Markdown, and `--json` every figure. `--units us`
writes feet, pounds, short tons and Fahrenheit.

A command exits 0 when all is in order and 3 when it has a finding, a line starting
"Check:" that wants looking at. It exits 2 for a command line it cannot use and 1 when a
file cannot be read.

## The farm record

The record is a JSON file of rooms and fills that the farm keeps as it goes. `new` starts
one, `record` adds fills, flushes and emptied rooms to it, `lint` checks it, and `info`,
`yields`, `compare`, `board` and `report` read it, and `trace` names the fill a pick grew
on. `schema` writes its JSON Schema for an editor to check the
file as it is typed. The example in `examples/hollow-lane.json` is a six room farm on a
weekly fill.

## Where the figures come from

The air is Buck's saturation vapour pressure with the dew point and wet bulb solved by
bisection. Pasteurisation, cook-out and sterilising are counted as lethality, the way
canners count it. Picked mushrooms cool by Newton's law and respire faster by a Q10 for
every ten degrees, which also sets how fast their shelf life is used up. Flies breed by
degree days. Sliced mushrooms dry at a falling rate that speeds up with warmer air and
slows with the square of the slice. Orders are filled oldest stock first, each day in the
order the book gives its customers. Each figure the program leans on is named in the
package that uses it.
