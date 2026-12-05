#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Keep per-artifact state: sets of (env,test) passed, (env,approver) approved, and a boolean list of deployed environments.
    // TODO: implement the solution and print the result
    return 0;
}
