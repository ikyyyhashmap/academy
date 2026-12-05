#include <bits/stdc++.h>
using namespace std;

// Round num/den (non-negative) to `places` decimals, half up, as a string.
string roundHalfUp(long long num, long long den, int places) {
    // TODO: integer half-up rounding
    (void)num; (void)den;
    return "0." + string(places, '0');
}

int main() {
    long long W, slo, rto, rpo; long long n;
    if (!(cin >> W >> slo >> rto >> rpo >> n)) return 0;
    vector<pair<long long, string>> events(n);
    for (auto& e : events) cin >> e.first >> e.second;

    long long budgetUnits = W * (10000 - slo);
    vector<pair<long long, long long>> intervals;  // [start, end)
    // TODO: build down intervals from DOWN/UP events; an open DOWN runs to W.

    long long downtime = 0;
    for (auto [s, e] : intervals) downtime += e - s;
    long long exhaustedAt = -1;
    // TODO: absolute minute at which cumulative downtime first reaches the budget

    string remaining = "over";
    if (downtime * 10000 < budgetUnits)
        remaining = roundHalfUp(budgetUnits - downtime * 10000, 10000, 1);
    string mttr = "0.00";
    if (!intervals.empty()) mttr = roundHalfUp(downtime, intervals.size(), 2);

    cout << "budget=" << roundHalfUp(budgetUnits, 10000, 1) << "\n";
    cout << "downtime=" << downtime << "\n";
    cout << "exhausted_at=" << (exhaustedAt < 0 ? "none" : to_string(exhaustedAt)) << "\n";
    cout << "remaining=" << remaining << "\n";
    cout << "mttr=" << mttr << "\n";
    for (size_t i = 0; i < intervals.size(); i++)
        cout << "incident " << i + 1 << " start=" << intervals[i].first
             << " end=" << intervals[i].second << " dur=" << intervals[i].second - intervals[i].first << "\n";
    // TODO: DR verdict (every incident dur <= RTO and downtime <= RPO)
    cout << "dr=fail\n";
    return 0;
}
