#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Parse both snapshots into dicts keyed by resource name, then diff them key by key, skipping ignored keys.
    // TODO: implement the solution and print the result
    return 0;
}
