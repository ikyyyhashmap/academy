#include <bits/stdc++.h>
using namespace std;

int main() {
    int n; if (!(cin >> n)) return 0;
    vector<string> ids(n), status(n), refs(n);
    vector<vector<string>> sup(n);
    vector<int> reviewed(n);
    for (int i = 0; i < n; i++) {
        cin >> ids[i] >> status[i];
        string tok; cin >> tok;
        while (tok != ";") { sup[i].push_back(tok); cin >> tok; }
        cin >> reviewed[i];
    }
    unordered_map<string, int> index;
    for (int i = 0; i < n; i++) index[ids[i]] = i;

    vector<string> findings;
    // TODO R1..R6 per record in input order

    // TODO graph u -> v (u supersedes v), cycle detection (SCC size > 1 -> "<id> cycle"),
    // then Kahn with a min-priority queue, replacement before the replaced record.
    for (const string& f : findings) cout << f << "\n";
    cout << "order=none\n";
    return 0;
}
