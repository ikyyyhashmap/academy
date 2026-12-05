# Platform Adoption and Cognitive Load Scorecard

An internal platform is a product: its roadmap is prioritised by adoption and by how much
undifferentiated toil it removes per team, net of what the platform costs to maintain. Each product
team reports engineers, weekly toil hours and which platform capabilities it uses; the scorecard
shows which capabilities earn their keep and which teams are still above a healthy toil load.

## Task

Line 1: `T C` (teams, capabilities). Next C lines: `<cap> <hours_saved_per_team> <maint_cost>`.
Next T lines: `<team> <engineers> <toil_h_per_week> <used>` where `used` is a comma list of
capability names or `-`. Compute and print:
1. For each capability name sorted: `<cap> teams=<users>/<T> adoption=<p>% net_hours=<n>` where
   `p = floor(users * 100 / T)` (0 if T is 0) and `n = sum over user teams of
   min(team_toil, hours_saved) - maint_cost`.
2. `toil_before <b> toil_after <a> reduction <b-a>` where a team's toil after adoption is
   `max(toil - sum(hours_saved of used capabilities), 0)` (savings are not capped per capability
   here; only the floor at 0 applies).
3. For each team sorted by name: `<team> engineers=<e> toil_before=<x> toil_after=<y> load=<tier>`
   where tier is `LOW` if `y <= 4 * e` else `HIGH` (4 hours per engineer per week is the ceiling).

## Input

0 <= T <= 200, 0 <= C <= 50. 1 <= engineers <= 50 (may be 0 only when the team line is absent,
i.e. T=0). 0 <= hours, toil <= 1000. Capability names are [a-z-]. A team's `used` list references
existing capabilities and has no duplicates.

## Output

Section 1 lines sorted by capability, then section 2 line, then section 3 lines sorted by team.
No blank lines; integers only.

## Sample

Input:
```text
4 2
pipeline 4 3
dashboard 2 5
checkout 5 20 pipeline
payments 6 30 pipeline,dashboard
search 3 4 -
data 2 12 dashboard
```

Output:
```text
dashboard teams=2/4 adoption=50% net_hours=-1
pipeline teams=2/4 adoption=50% net_hours=5
toil_before 66 toil_after 54 reduction 12
checkout engineers=5 toil_before=20 toil_after=16 load=LOW
data engineers=2 toil_before=12 toil_after=10 load=HIGH
payments engineers=6 toil_before=30 toil_after=24 load=LOW
search engineers=3 toil_before=4 toil_after=4 load=LOW
```

## Notes

Section 1 caps a team's saving at its own toil; section 2 does not (it only floors the result at 0).
A team can list several capabilities; savings add up.
