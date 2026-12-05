#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Scan events once keeping current ic/ops/sev/mitigated state and a violations list, then compute update gaps in a second pass.
    // TODO: implement the solution and print the result
    return 0;
}
