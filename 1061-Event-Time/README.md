# 1061 - Event Time

## Description

Peter is organizing an event in his University. The event will be in April month, beginning and finishing within April month. Calculate the event duration and print it in days, hours, minutes, and seconds:

- `W dia(s)`
- `X hora(s)`
- `Y minuto(s)`
- `Z segundo(s)`

**Obs.:** Consider that the event of the test case has a minimum duration of one minute.

## Specifications

- **Time Limit:** 1 second

## Input

The first line contains the beginning day in the format `Dia xx`. The next line contains the start time (`hh : mm : ss`). Follow two lines with the same format for the end of the event.

## Output

Print the duration with one unit per line (`0` when a unit is null), matching the sample output.

## Samples

| Input                                          | Output                                                |
| :--------------------------------------------- | :---------------------------------------------------- |
| Dia 5<br>08 : 12 : 23<br>Dia 9<br>06 : 13 : 23 | 3 dia(s)<br>22 hora(s)<br>1 minuto(s)<br>0 segundo(s) |
